use std::{
    collections::VecDeque,
    sync::{mpsc, Arc},
    thread,
    time::Instant,
};

use crate::observability::ServiceMetrics;
use crate::protocol::ServerMessage;
use crate::{
    protocol::ClientCommand,
    room::{Room, RoomError},
};
use sessionforge_dungeon_mode::DungeonResult;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum QueueError {
    Full,
}

#[derive(Debug, Clone)]
pub struct OutboundQueue {
    capacity: usize,
    messages: VecDeque<ServerMessage>,
}

impl OutboundQueue {
    pub fn new(capacity: usize) -> Self {
        Self {
            capacity: capacity.max(1),
            messages: VecDeque::new(),
        }
    }
    pub fn push(&mut self, message: ServerMessage) -> Result<(), QueueError> {
        if self.messages.len() >= self.capacity {
            return Err(QueueError::Full);
        }
        self.messages.push_back(message);
        Ok(())
    }
    pub fn pop(&mut self) -> Option<ServerMessage> {
        self.messages.pop_front()
    }
    pub fn len(&self) -> usize {
        self.messages.len()
    }
    pub fn is_empty(&self) -> bool {
        self.messages.is_empty()
    }
}

enum ActorMessage {
    Command(
        ClientCommand,
        mpsc::Sender<Result<CommandOutcome, RoomError>>,
    ),
    Join(String, mpsc::Sender<Result<String, RoomError>>),
    Reconnect(
        String,
        String,
        mpsc::Sender<Result<crate::room::ReconnectSnapshot, RoomError>>,
    ),
    Disconnect(String, mpsc::Sender<Result<String, RoomError>>),
    Tick(u64),
    Snapshot(mpsc::Sender<crate::room::ReconnectSnapshot>),
    Stop,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct CommandOutcome {
    pub terminal: Option<DungeonResult>,
}

/// A room is mutated by one worker thread. Network adapters submit messages
/// and never hold the authoritative state or block the tick loop.
pub struct RoomActor {
    sender: mpsc::Sender<ActorMessage>,
    worker: Option<thread::JoinHandle<()>>,
}

impl RoomActor {
    pub fn spawn(room: Room) -> Self {
        Self::spawn_with_metrics(room, Arc::new(ServiceMetrics::default()))
    }

    pub fn spawn_with_metrics(mut room: Room, metrics: Arc<ServiceMetrics>) -> Self {
        let (sender, receiver) = mpsc::channel();
        let worker = thread::spawn(move || {
            while let Ok(message) = receiver.recv() {
                match message {
                    ActorMessage::Command(command, reply) => {
                        let result = room.apply(command).map(|_| CommandOutcome {
                            terminal: room.take_terminal_result(),
                        });
                        let _ = reply.send(result);
                    }
                    ActorMessage::Join(player_id, reply) => {
                        let _ = reply.send(room.join(&player_id));
                    }
                    ActorMessage::Reconnect(player_id, token, reply) => {
                        let _ = reply.send(room.reconnect(&player_id, &token));
                    }
                    ActorMessage::Disconnect(player_id, reply) => {
                        let _ = reply.send(room.disconnect(&player_id));
                    }
                    ActorMessage::Tick(delta_ms) => {
                        let started = Instant::now();
                        room.tick(delta_ms);
                        metrics.observe_room_tick(started.elapsed().as_nanos());
                    }
                    ActorMessage::Snapshot(reply) => {
                        let _ = reply.send(crate::room::ReconnectSnapshot {
                            room_id: room.id().to_owned(),
                            snapshot: room.snapshot(),
                        });
                    }
                    ActorMessage::Stop => break,
                }
            }
        });
        Self {
            sender,
            worker: Some(worker),
        }
    }

    pub fn apply(&self, command: ClientCommand) -> Result<(), RoomError> {
        self.apply_with_terminal(command).map(|_| ())
    }

    pub fn apply_with_terminal(&self, command: ClientCommand) -> Result<CommandOutcome, RoomError> {
        let (reply, receiver) = mpsc::channel();
        self.sender
            .send(ActorMessage::Command(command, reply))
            .map_err(|_| RoomError::Closed)?;
        receiver.recv().map_err(|_| RoomError::Closed)?
    }

    pub fn join(&self, player_id: &str) -> Result<String, RoomError> {
        let (reply, receiver) = mpsc::channel();
        self.sender
            .send(ActorMessage::Join(player_id.to_owned(), reply))
            .map_err(|_| RoomError::Closed)?;
        receiver.recv().map_err(|_| RoomError::Closed)?
    }

    pub fn reconnect(
        &self,
        player_id: &str,
        token: &str,
    ) -> Result<crate::room::ReconnectSnapshot, RoomError> {
        let (reply, receiver) = mpsc::channel();
        self.sender
            .send(ActorMessage::Reconnect(
                player_id.to_owned(),
                token.to_owned(),
                reply,
            ))
            .map_err(|_| RoomError::Closed)?;
        receiver.recv().map_err(|_| RoomError::Closed)?
    }

    pub fn disconnect(&self, player_id: &str) -> Result<String, RoomError> {
        let (reply, receiver) = mpsc::channel();
        self.sender
            .send(ActorMessage::Disconnect(player_id.to_owned(), reply))
            .map_err(|_| RoomError::Closed)?;
        receiver.recv().map_err(|_| RoomError::Closed)?
    }

    pub fn tick(&self, delta_ms: u64) -> Result<(), RoomError> {
        self.sender
            .send(ActorMessage::Tick(delta_ms))
            .map_err(|_| RoomError::Closed)
    }

    pub fn snapshot(&self) -> Result<crate::room::ReconnectSnapshot, RoomError> {
        let (reply, receiver) = mpsc::channel();
        self.sender
            .send(ActorMessage::Snapshot(reply))
            .map_err(|_| RoomError::Closed)?;
        receiver.recv().map_err(|_| RoomError::Closed)
    }
}

impl Drop for RoomActor {
    fn drop(&mut self) {
        let _ = self.sender.send(ActorMessage::Stop);
        if let Some(worker) = self.worker.take() {
            let _ = worker.join();
        }
    }
}
