use std::sync::Arc;

use futures_util::{SinkExt, StreamExt};
use serde_json::json;
use sessionforge_session::{
    connection::RoomActor,
    room::Room,
    server::{serve_connection, ClientFrame, ServerConfig, ServerFrame},
};
use tokio_tungstenite::{client_async, tungstenite::Message};

async fn start_server(
    actor: Arc<RoomActor>,
) -> tokio_tungstenite::WebSocketStream<tokio::io::DuplexStream> {
    let (client_stream, server_stream) = tokio::io::duplex(64 * 1024);
    tokio::spawn(async move {
        serve_connection(server_stream, actor, ServerConfig::default())
            .await
            .unwrap();
    });
    client_async("ws://sessionforge.test", client_stream)
        .await
        .unwrap()
        .0
}

async fn authenticate(socket: &mut tokio_tungstenite::WebSocketStream<tokio::io::DuplexStream>) {
    socket
        .send(Message::Text(
            serde_json::to_string(&ClientFrame::Auth {
                protocol_version: 1,
                player_id: "player-a".into(),
                access_token: "test-token".into(),
            })
            .unwrap()
            .into(),
        ))
        .await
        .unwrap();
    assert_eq!(
        serde_json::from_str::<ServerFrame>(
            socket.next().await.unwrap().unwrap().to_text().unwrap(),
        )
        .unwrap(),
        ServerFrame::Authenticated {
            player_id: "player-a".into()
        }
    );
}

#[tokio::test]
async fn websocket_auth_join_and_invalid_command_are_mapped_to_stable_frames() {
    let actor = Arc::new(RoomActor::spawn(Room::empty("room-1")));
    let mut socket = start_server(actor).await;

    socket
        .send(Message::Text(
            serde_json::to_string(&ClientFrame::Auth {
                protocol_version: 1,
                player_id: "player-a".into(),
                access_token: "test-token".into(),
            })
            .unwrap()
            .into(),
        ))
        .await
        .unwrap();
    assert_eq!(
        serde_json::from_str::<ServerFrame>(
            socket.next().await.unwrap().unwrap().to_text().unwrap()
        )
        .unwrap(),
        ServerFrame::Authenticated {
            player_id: "player-a".into()
        }
    );

    socket
        .send(Message::Text(
            serde_json::to_string(&ClientFrame::Join {
                room_id: "room-1".into(),
                reconnect_token: None,
            })
            .unwrap()
            .into(),
        ))
        .await
        .unwrap();
    let joined = socket.next().await.unwrap().unwrap();
    let joined: ServerFrame = serde_json::from_str(joined.to_text().unwrap()).unwrap();
    assert!(matches!(joined, ServerFrame::Joined { .. }));

    socket
        .send(Message::Text(
            json!({"type":"move","sequence":0,"dx":9,"dy":0})
                .to_string()
                .into(),
        ))
        .await
        .unwrap();
    assert_eq!(
        serde_json::from_str::<ServerFrame>(
            socket.next().await.unwrap().unwrap().to_text().unwrap()
        )
        .unwrap(),
        ServerFrame::Error {
            code: "invalid_command".into()
        }
    );

    socket
        .send(Message::Text(
            serde_json::to_string(&ClientFrame::Attack {
                sequence: 0,
                enemy_id: 1,
                damage: 100,
            })
            .unwrap()
            .into(),
        ))
        .await
        .unwrap();
    let snapshot: ServerFrame =
        serde_json::from_str(socket.next().await.unwrap().unwrap().to_text().unwrap()).unwrap();
    assert!(matches!(snapshot, ServerFrame::Snapshot { .. }));
    let terminal: ServerFrame =
        serde_json::from_str(socket.next().await.unwrap().unwrap().to_text().unwrap()).unwrap();
    assert_eq!(
        terminal,
        ServerFrame::Finished {
            event_id: "room-1:terminal:v1".into(),
            result: sessionforge_session::server::TerminalFrame::Completed { reward_points: 100 },
        }
    );
}

#[tokio::test]
async fn websocket_reconnect_restores_the_authoritative_snapshot() {
    let actor = Arc::new(RoomActor::spawn(Room::empty("room-1")));
    let mut first = start_server(Arc::clone(&actor)).await;
    authenticate(&mut first).await;
    first
        .send(Message::Text(
            serde_json::to_string(&ClientFrame::Join {
                room_id: "room-1".into(),
                reconnect_token: None,
            })
            .unwrap()
            .into(),
        ))
        .await
        .unwrap();
    let joined: ServerFrame =
        serde_json::from_str(first.next().await.unwrap().unwrap().to_text().unwrap()).unwrap();
    let reconnect_token = match joined {
        ServerFrame::Joined {
            reconnect_token, ..
        } => reconnect_token,
        other => panic!("expected joined frame, got {other:?}"),
    };
    first
        .send(Message::Text(
            serde_json::to_string(&ClientFrame::Close).unwrap().into(),
        ))
        .await
        .unwrap();
    assert_eq!(
        serde_json::from_str::<ServerFrame>(
            first.next().await.unwrap().unwrap().to_text().unwrap(),
        )
        .unwrap(),
        ServerFrame::Closed
    );
    drop(first);

    let mut second = start_server(actor).await;
    authenticate(&mut second).await;
    second
        .send(Message::Text(
            serde_json::to_string(&ClientFrame::Join {
                room_id: "room-1".into(),
                reconnect_token: Some(reconnect_token),
            })
            .unwrap()
            .into(),
        ))
        .await
        .unwrap();
    let rejoined: ServerFrame =
        serde_json::from_str(second.next().await.unwrap().unwrap().to_text().unwrap()).unwrap();
    assert!(matches!(rejoined, ServerFrame::Joined { .. }));
}
