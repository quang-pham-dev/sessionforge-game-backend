use std::{
    collections::BTreeMap,
    sync::{Arc, Mutex},
    time::{Duration, Instant},
};

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum TicketStatus {
    Queued,
    Assigned { room_id: String },
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MatchTicket {
    pub ticket_id: String,
    pub player_id: String,
    pub request_id: String,
    pub status: TicketStatus,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Assignment {
    pub room_id: String,
    pub session_endpoint: String,
    pub players: Vec<String>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum MatchError {
    Expired,
    NotFound,
    NotEnoughPlayers,
}

pub trait RedisStore: Send + Sync + Clone + 'static {
    fn set(&self, key: String, value: String, ttl: Duration);
    fn get(&self, key: &str) -> Option<String>;
    fn delete(&self, key: &str);
}

#[derive(Clone, Default)]
pub struct FakeRedisStore {
    values: Arc<Mutex<BTreeMap<String, (String, Instant)>>>,
}

impl RedisStore for FakeRedisStore {
    fn set(&self, key: String, value: String, ttl: Duration) {
        self.values
            .lock()
            .unwrap()
            .insert(key, (value, Instant::now() + ttl));
    }
    fn get(&self, key: &str) -> Option<String> {
        let mut values = self.values.lock().unwrap();
        let (value, expires_at) = values.get(key)?.clone();
        if expires_at <= Instant::now() {
            values.remove(key);
            None
        } else {
            Some(value)
        }
    }
    fn delete(&self, key: &str) {
        self.values.lock().unwrap().remove(key);
    }
}

pub struct Matchmaking<S: RedisStore> {
    store: S,
    state: Mutex<QueueState>,
}

#[derive(Default)]
struct QueueState {
    next_ticket: u64,
    next_room: u64,
    tickets: BTreeMap<String, MatchTicket>,
    player_tickets: BTreeMap<String, String>,
    queue: Vec<String>,
}

impl<S: RedisStore> Matchmaking<S> {
    pub fn new(store: S) -> Self {
        Self {
            store,
            state: Mutex::new(QueueState::default()),
        }
    }

    pub fn enqueue(&self, player_id: &str, request_id: &str) -> Result<MatchTicket, MatchError> {
        self.enqueue_with_ttl(player_id, request_id, 300)
    }

    pub fn enqueue_with_ttl(
        &self,
        player_id: &str,
        request_id: &str,
        ttl_seconds: u64,
    ) -> Result<MatchTicket, MatchError> {
        let mut state = self.state.lock().unwrap();
        if let Some(ticket_id) = state.player_tickets.get(player_id).cloned() {
            if let Some(ticket) = state.tickets.get(&ticket_id).cloned() {
                if self.store.get(&format!("ticket:{ticket_id}")).is_some() {
                    return Ok(ticket);
                }
                state.tickets.remove(&ticket_id);
                state.player_tickets.remove(player_id);
                state.queue.retain(|id| id != &ticket_id);
            }
        }
        let request_key = format!("request:{player_id}:{request_id}");
        if let Some(ticket_id) = self.store.get(&request_key) {
            if let Some(ticket) = state.tickets.get(&ticket_id).cloned() {
                return Ok(ticket);
            }
        }
        state.next_ticket += 1;
        let ticket_id = format!("ticket-{}", state.next_ticket);
        let ticket = MatchTicket {
            ticket_id: ticket_id.clone(),
            player_id: player_id.to_owned(),
            request_id: request_id.to_owned(),
            status: TicketStatus::Queued,
        };
        state.tickets.insert(ticket_id.clone(), ticket.clone());
        state
            .player_tickets
            .insert(player_id.to_owned(), ticket_id.clone());
        state.queue.push(ticket_id.clone());
        let ttl = Duration::from_secs(ttl_seconds);
        self.store
            .set(format!("ticket:{ticket_id}"), ticket_id.clone(), ttl);
        self.store.set(request_key, ticket_id, ttl);
        Ok(ticket)
    }

    pub fn cancel(&self, player_id: &str) -> Result<bool, MatchError> {
        let mut state = self.state.lock().unwrap();
        let Some(ticket_id) = state.player_tickets.remove(player_id) else {
            return Ok(false);
        };
        state.queue.retain(|id| id != &ticket_id);
        state.tickets.remove(&ticket_id);
        self.store.delete(&format!("ticket:{ticket_id}"));
        Ok(true)
    }

    pub fn status(&self, player_id: &str) -> Option<TicketStatus> {
        let mut state = self.state.lock().unwrap();
        let ticket_id = state.player_tickets.get(player_id)?.clone();
        if self.store.get(&format!("ticket:{ticket_id}")).is_none() {
            state.player_tickets.remove(player_id);
            state.tickets.remove(&ticket_id);
            state.queue.retain(|id| id != &ticket_id);
            return None;
        }
        state
            .tickets
            .get(&ticket_id)
            .map(|ticket| ticket.status.clone())
    }

    pub fn assign_next(&self) -> Result<Assignment, MatchError> {
        let mut state = self.state.lock().unwrap();
        if state.queue.len() < 2 {
            return Err(MatchError::NotEnoughPlayers);
        }
        let assignment_size = state.queue.len().min(4);
        let ticket_ids = state.queue.drain(..assignment_size).collect::<Vec<_>>();
        state.next_room += 1;
        let room_id = format!("room-{}", state.next_room);
        let players = ticket_ids
            .iter()
            .filter_map(|id| {
                state.tickets.get_mut(id).map(|ticket| {
                    ticket.status = TicketStatus::Assigned {
                        room_id: room_id.clone(),
                    };
                    ticket.player_id.clone()
                })
            })
            .collect();
        Ok(Assignment {
            room_id,
            session_endpoint: "ws://sessionforge-session:9000".into(),
            players,
        })
    }

    pub fn active_ticket_count(&self) -> usize {
        self.state.lock().unwrap().tickets.len()
    }
}
