use std::{
    sync::Arc,
    time::{Duration, Instant},
};

use futures_util::{SinkExt, StreamExt};
use serde::{Deserialize, Serialize};
use tokio::io::{AsyncRead, AsyncWrite};
use tokio::time::timeout;
use tokio_tungstenite::{accept_async, tungstenite::Message, WebSocketStream};

use crate::connection::{OutboundQueue, QueueError, RoomActor};
use crate::events::{publish_terminal_once_with_players, EventPublisher};
use crate::observability::ServiceMetrics;
use crate::protocol::ClientCommand;
use crate::room::RoomError;
use sessionforge_dungeon_mode::DungeonResult;

pub const SESSION_PROTOCOL_VERSION: u32 = 1;

pub trait Authenticator: Send + Sync {
    fn authenticate(&self, player_id: &str, access_token: &str) -> Result<(), AuthError>;
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct AuthError;

#[derive(Debug, Default)]
pub struct AllowAllAuthenticator;

impl Authenticator for AllowAllAuthenticator {
    fn authenticate(&self, _player_id: &str, _access_token: &str) -> Result<(), AuthError> {
        Ok(())
    }
}

#[derive(Debug, Clone, Deserialize, Serialize, PartialEq, Eq)]
#[serde(tag = "type", rename_all = "snake_case")]
pub enum ClientFrame {
    Auth {
        protocol_version: u32,
        player_id: String,
        access_token: String,
    },
    Join {
        room_id: String,
        reconnect_token: Option<String>,
    },
    Move {
        sequence: u64,
        dx: i32,
        dy: i32,
    },
    Attack {
        sequence: u64,
        enemy_id: u32,
        damage: i32,
    },
    Ping,
    Close,
}

#[derive(Debug, Clone, Deserialize, Serialize, PartialEq, Eq)]
#[serde(tag = "type", rename_all = "snake_case")]
pub enum ServerFrame {
    Authenticated {
        player_id: String,
    },
    Joined {
        protocol_version: u32,
        room_id: String,
        reconnect_token: String,
        enemy_health: i32,
    },
    Snapshot {
        protocol_version: u32,
        room_id: String,
        enemy_health: i32,
    },
    Finished {
        event_id: String,
        result: TerminalFrame,
    },
    Pong,
    Error {
        code: String,
    },
    Closed,
}

#[derive(Debug, Clone, Deserialize, Serialize, PartialEq, Eq)]
#[serde(tag = "type", rename_all = "snake_case")]
pub enum TerminalFrame {
    Completed { reward_points: u32 },
    Failed { reason: String },
}

#[derive(Clone)]
pub struct ServerConfig {
    pub max_frame_size: usize,
    pub outbound_capacity: usize,
    pub max_messages_per_second: u32,
    pub write_timeout: Duration,
    pub authenticator: Arc<dyn Authenticator>,
    pub terminal_publisher: Option<Arc<tokio::sync::Mutex<dyn EventPublisher>>>,
    pub metrics: Arc<ServiceMetrics>,
}

impl Default for ServerConfig {
    fn default() -> Self {
        Self {
            max_frame_size: 16 * 1024,
            outbound_capacity: 64,
            max_messages_per_second: 30,
            write_timeout: Duration::from_secs(5),
            authenticator: Arc::new(AllowAllAuthenticator),
            terminal_publisher: None,
            metrics: Arc::new(ServiceMetrics::default()),
        }
    }
}

#[derive(Debug)]
pub enum ServerError {
    Transport(tokio_tungstenite::tungstenite::Error),
    Serialization(serde_json::Error),
    QueueFull,
    Event(String),
}

impl From<tokio_tungstenite::tungstenite::Error> for ServerError {
    fn from(error: tokio_tungstenite::tungstenite::Error) -> Self {
        Self::Transport(error)
    }
}

impl From<serde_json::Error> for ServerError {
    fn from(error: serde_json::Error) -> Self {
        Self::Serialization(error)
    }
}

pub async fn serve_connection<S>(
    stream: S,
    actor: Arc<RoomActor>,
    config: ServerConfig,
) -> Result<(), ServerError>
where
    S: AsyncRead + AsyncWrite + Unpin,
{
    let socket = accept_async(stream).await?;
    serve_socket(socket, actor, config).await
}

async fn serve_socket<S>(
    mut socket: WebSocketStream<S>,
    actor: Arc<RoomActor>,
    config: ServerConfig,
) -> Result<(), ServerError>
where
    S: AsyncRead + AsyncWrite + Unpin,
{
    let mut outbound = OutboundQueue::new(config.outbound_capacity);
    let mut authenticated_player = None;
    let mut joined = false;
    let mut rate_window = Instant::now();
    let mut rate_count = 0_u32;

    while let Some(message) = socket.next().await {
        let message = message?;
        let Message::Text(text) = message else {
            if matches!(message, Message::Close(_)) {
                break;
            }
            continue;
        };
        if text.len() > config.max_frame_size {
            send_frame(
                &mut socket,
                &mut outbound,
                ServerFrame::Error {
                    code: "frame_too_large".into(),
                },
                &config,
            )
            .await?;
            break;
        }
        if rate_window.elapsed() >= Duration::from_secs(1) {
            rate_window = Instant::now();
            rate_count = 0;
        }
        rate_count += 1;
        if rate_count > config.max_messages_per_second {
            send_frame(
                &mut socket,
                &mut outbound,
                ServerFrame::Error {
                    code: "rate_limited".into(),
                },
                &config,
            )
            .await?;
            break;
        }

        let frame = match serde_json::from_str::<ClientFrame>(&text) {
            Ok(frame) => frame,
            Err(_) => {
                send_frame(
                    &mut socket,
                    &mut outbound,
                    ServerFrame::Error {
                        code: "invalid_frame".into(),
                    },
                    &config,
                )
                .await?;
                continue;
            }
        };

        match frame {
            ClientFrame::Auth {
                protocol_version,
                player_id,
                access_token,
            } if protocol_version == SESSION_PROTOCOL_VERSION
                && !player_id.is_empty()
                && !access_token.is_empty() =>
            {
                if config
                    .authenticator
                    .authenticate(&player_id, &access_token)
                    .is_err()
                {
                    send_error(&mut socket, &mut outbound, "unauthorized", &config).await?;
                    continue;
                }
                authenticated_player = Some(player_id.clone());
                send_frame(
                    &mut socket,
                    &mut outbound,
                    ServerFrame::Authenticated { player_id },
                    &config,
                )
                .await?;
            }
            ClientFrame::Auth { .. } => {
                send_error(&mut socket, &mut outbound, "unsupported_protocol", &config).await?;
            }
            ClientFrame::Join {
                room_id,
                reconnect_token,
            } => {
                let Some(player_id) = authenticated_player.as_deref() else {
                    send_error(&mut socket, &mut outbound, "unauthenticated", &config).await?;
                    continue;
                };
                let result: Result<(String, i32), RoomError> = if let Some(token) = reconnect_token
                {
                    actor.reconnect(player_id, &token).map(|snapshot| {
                        config.metrics.inc_reconnects();
                        (token, snapshot.snapshot.enemy_health)
                    })
                } else {
                    let token = match actor.join(player_id) {
                        Ok(token) => token,
                        Err(error) => {
                            send_error(
                                &mut socket,
                                &mut outbound,
                                room_error_code(&error),
                                &config,
                            )
                            .await?;
                            continue;
                        }
                    };
                    actor
                        .snapshot()
                        .map(|snapshot| (token, snapshot.snapshot.enemy_health))
                };
                match result {
                    Ok((token, enemy_health)) => {
                        joined = true;
                        send_frame(
                            &mut socket,
                            &mut outbound,
                            ServerFrame::Joined {
                                protocol_version: SESSION_PROTOCOL_VERSION,
                                room_id,
                                reconnect_token: token,
                                enemy_health,
                            },
                            &config,
                        )
                        .await?;
                    }
                    Err(error) => {
                        send_error(&mut socket, &mut outbound, room_error_code(&error), &config)
                            .await?;
                    }
                }
            }
            ClientFrame::Move { sequence, dx, dy } => {
                let Some(player_id) = authenticated_player.as_deref() else {
                    send_error(&mut socket, &mut outbound, "unauthenticated", &config).await?;
                    continue;
                };
                if !joined {
                    send_error(&mut socket, &mut outbound, "not_in_room", &config).await?;
                    continue;
                }
                handle_command(
                    &mut socket,
                    &mut outbound,
                    &actor,
                    ClientCommand::Move {
                        player_id: player_id.into(),
                        sequence,
                        dx,
                        dy,
                    },
                    &config,
                )
                .await?;
            }
            ClientFrame::Attack {
                sequence,
                enemy_id,
                damage,
            } => {
                let Some(player_id) = authenticated_player.as_deref() else {
                    send_error(&mut socket, &mut outbound, "unauthenticated", &config).await?;
                    continue;
                };
                if !joined {
                    send_error(&mut socket, &mut outbound, "not_in_room", &config).await?;
                    continue;
                }
                handle_command(
                    &mut socket,
                    &mut outbound,
                    &actor,
                    ClientCommand::Attack {
                        player_id: player_id.into(),
                        sequence,
                        enemy_id,
                        damage,
                    },
                    &config,
                )
                .await?;
            }
            ClientFrame::Ping => {
                send_frame(&mut socket, &mut outbound, ServerFrame::Pong, &config).await?;
            }
            ClientFrame::Close => {
                send_frame(&mut socket, &mut outbound, ServerFrame::Closed, &config).await?;
                break;
            }
        }
    }

    if let Some(player_id) = authenticated_player {
        let _ = actor.disconnect(&player_id);
    }
    Ok(())
}

async fn handle_command<S>(
    socket: &mut WebSocketStream<S>,
    outbound: &mut OutboundQueue,
    actor: &RoomActor,
    command: ClientCommand,
    config: &ServerConfig,
) -> Result<(), ServerError>
where
    S: AsyncRead + AsyncWrite + Unpin,
{
    match actor.apply_with_terminal(command) {
        Ok(outcome) => {
            let snapshot = actor.snapshot().map_err(|_| ServerError::QueueFull)?;
            let room_id = snapshot.room_id.clone();
            send_frame(
                socket,
                outbound,
                ServerFrame::Snapshot {
                    protocol_version: SESSION_PROTOCOL_VERSION,
                    room_id,
                    enemy_health: snapshot.snapshot.enemy_health,
                },
                config,
            )
            .await?;
            if let Some(result) = outcome.terminal {
                if let Some(publisher) = &config.terminal_publisher {
                    let player_ids = snapshot
                        .snapshot
                        .players
                        .iter()
                        .map(|player| player.player_id.clone())
                        .collect::<Vec<_>>();
                    let mut publisher = publisher.lock().await;
                    publish_terminal_once_with_players(
                        &mut *publisher,
                        &snapshot.room_id,
                        &player_ids,
                        result.clone(),
                    )
                    .map_err(ServerError::Event)?;
                }
                send_frame(
                    socket,
                    outbound,
                    ServerFrame::Finished {
                        event_id: format!("{}:terminal:v1", snapshot.room_id),
                        result: terminal_frame(result),
                    },
                    config,
                )
                .await?;
            }
            Ok(())
        }
        Err(error) => {
            config.metrics.inc_command_rejections();
            send_error(socket, outbound, room_error_code(&error), config).await
        }
    }
}

fn terminal_frame(result: DungeonResult) -> TerminalFrame {
    match result {
        DungeonResult::Completed { reward_points } => TerminalFrame::Completed { reward_points },
        DungeonResult::Failed { reason } => TerminalFrame::Failed {
            reason: reason.into(),
        },
    }
}

async fn send_error<S>(
    socket: &mut WebSocketStream<S>,
    outbound: &mut OutboundQueue,
    code: &str,
    config: &ServerConfig,
) -> Result<(), ServerError>
where
    S: AsyncRead + AsyncWrite + Unpin,
{
    send_frame(
        socket,
        outbound,
        ServerFrame::Error { code: code.into() },
        config,
    )
    .await
}

async fn send_frame<S>(
    socket: &mut WebSocketStream<S>,
    outbound: &mut OutboundQueue,
    frame: ServerFrame,
    config: &ServerConfig,
) -> Result<(), ServerError>
where
    S: AsyncRead + AsyncWrite + Unpin,
{
    let message = serde_json::to_string(&frame)?;
    outbound
        .push(crate::protocol::ServerMessage::Error(message))
        .map_err(|QueueError::Full| {
            config.metrics.inc_command_rejections();
            ServerError::QueueFull
        })?;
    config.metrics.set_queue_depth(outbound.len());
    let Some(crate::protocol::ServerMessage::Error(message)) = outbound.pop() else {
        return Err(ServerError::QueueFull);
    };
    config.metrics.set_queue_depth(outbound.len());
    timeout(
        config.write_timeout,
        socket.send(Message::Text(message.into())),
    )
    .await
    .map_err(|_| ServerError::QueueFull)?
    .map_err(ServerError::Transport)
}

fn room_error_code(error: &RoomError) -> &'static str {
    match error {
        RoomError::CapacityReached => "room_full",
        RoomError::DuplicateJoin => "duplicate_join",
        RoomError::NotMember => "not_in_room",
        RoomError::InvalidReconnectToken => "invalid_reconnect_token",
        RoomError::Finished => "room_finished",
        RoomError::Closed => "room_closed",
        RoomError::Game(_) => "invalid_command",
    }
}
