use sessionforge_dungeon_mode::DungeonResult;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct TerminalEvent {
    pub event_id: String,
    pub event_type: &'static str,
    pub room_id: String,
    pub result: DungeonResult,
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
