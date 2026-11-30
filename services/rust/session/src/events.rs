use serde::Serialize;
use sessionforge_dungeon_mode::DungeonResult;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct TerminalEvent {
    pub event_id: String,
    pub event_type: &'static str,
    pub room_id: String,
    pub result: DungeonResult,
}

impl TerminalEvent {
    pub fn to_json(&self, player_ids: &[String]) -> Result<Vec<u8>, serde_json::Error> {
        let (xp, reward_points) = match self.result {
            DungeonResult::Completed { reward_points } => (0, reward_points),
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

pub trait EventPublisher {
    fn publish(&mut self, event: TerminalEvent) -> Result<(), String>;
}

pub fn publish_terminal_once<P: EventPublisher>(
    publisher: &mut P,
    room_id: &str,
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
    };
    publisher.publish(event)?;
    Ok(true)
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
