use std::{collections::HashSet, sync::Arc, time::Duration};

use rdkafka::{
    config::ClientConfig,
    producer::{FutureProducer, FutureRecord},
};
use serde::Serialize;
use sessionforge_dungeon_mode::DungeonResult;
use tokio::sync::{mpsc, Mutex};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct TerminalEvent {
    pub event_id: String,
    pub event_type: &'static str,
    pub room_id: String,
    pub result: DungeonResult,
    pub player_ids: Vec<String>,
}

impl TerminalEvent {
    pub fn to_json(&self, player_ids: &[String]) -> Result<Vec<u8>, serde_json::Error> {
        let (xp, reward_points) = match self.result {
            DungeonResult::Completed { reward_points } => (50, reward_points),
            DungeonResult::Failed { .. } => (0, 0),
        };
        serde_json::to_vec(&TerminalEventPayload {
            event_id: &self.event_id,
            event_type: self.event_type,
            version: 1,
            room_id: &self.room_id,
            player_ids,
            xp,
            reward_points,
        })
    }
}

#[derive(Serialize)]
struct TerminalEventPayload<'a> {
    event_id: &'a str,
    event_type: &'a str,
    version: u32,
    room_id: &'a str,
    player_ids: &'a [String],
    xp: u32,
    reward_points: u32,
}

pub trait EventPublisher: Send {
    fn publish(&mut self, event: TerminalEvent) -> Result<(), String>;
}

pub fn publish_terminal_once<P: EventPublisher + ?Sized>(
    publisher: &mut P,
    room_id: &str,
    result: DungeonResult,
) -> Result<bool, String> {
    publish_terminal_once_with_players(publisher, room_id, &[], result)
}

pub fn publish_terminal_once_with_players<P: EventPublisher + ?Sized>(
    publisher: &mut P,
    room_id: &str,
    player_ids: &[String],
    result: DungeonResult,
) -> Result<bool, String> {
    let event = TerminalEvent {
        event_id: format!("{room_id}:terminal:v1"),
        event_type: match &result {
            DungeonResult::Completed { .. } => "dungeon.completed.v1",
            DungeonResult::Failed { .. } => "dungeon.failed.v1",
        },
        room_id: room_id.to_owned(),
        result,
        player_ids: player_ids.to_vec(),
    };
    publisher.publish(event)?;
    Ok(true)
}

pub struct KafkaEventPublisher {
    sender: mpsc::Sender<TerminalEvent>,
    published: Arc<Mutex<HashSet<String>>>,
}

impl KafkaEventPublisher {
    pub fn new(
        _topic: impl Into<String>,
        capacity: usize,
    ) -> (Self, mpsc::Receiver<TerminalEvent>) {
        let (sender, receiver) = mpsc::channel(capacity.max(1));
        (
            Self {
                sender,
                published: Arc::new(Mutex::new(HashSet::new())),
            },
            receiver,
        )
    }

    pub async fn run(
        mut receiver: mpsc::Receiver<TerminalEvent>,
        brokers: Vec<String>,
        topic: String,
    ) -> Result<(), String> {
        let producer: FutureProducer = ClientConfig::new()
            .set("bootstrap.servers", brokers.join(","))
            .set("acks", "all")
            .set("message.timeout.ms", "5000")
            .create()
            .map_err(|error| format!("build Kafka producer: {error}"))?;
        while let Some(event) = receiver.recv().await {
            let payload = event
                .to_json(&event.player_ids)
                .map_err(|error| format!("serialize terminal event: {error}"))?;
            producer
                .send(
                    FutureRecord::to(&topic)
                        .key(&event.event_id)
                        .payload(payload.as_slice()),
                    Duration::from_secs(5),
                )
                .await
                .map_err(|(error, _)| format!("publish terminal event: {error}"))?;
        }
        Ok(())
    }
}

impl EventPublisher for KafkaEventPublisher {
    fn publish(&mut self, event: TerminalEvent) -> Result<(), String> {
        let mut published = self
            .published
            .try_lock()
            .map_err(|_| "Kafka publisher dedupe lock is busy".to_owned())?;
        if !published.insert(event.event_id.clone()) {
            return Ok(());
        }
        self.sender
            .try_send(event)
            .map_err(|error| format!("queue terminal event: {error}"))
    }
}

#[derive(Default)]
pub struct MemoryPublisher {
    pub events: Vec<TerminalEvent>,
}

impl EventPublisher for MemoryPublisher {
    fn publish(&mut self, event: TerminalEvent) -> Result<(), String> {
        if self
            .events
            .iter()
            .any(|existing| existing.event_id == event.event_id)
        {
            return Ok(());
        }
        self.events.push(event);
        Ok(())
    }
}
