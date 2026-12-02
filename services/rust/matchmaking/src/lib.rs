use std::{
    collections::BTreeMap,
    sync::{Arc, Mutex},
    time::{Duration, Instant},
};

pub mod grpc;
pub mod health;
pub mod observability;
pub mod redis_store;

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
    AlreadyQueued,
    StoreUnavailable(String),
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct StoreError(pub String);

pub trait RedisStore: Send + Sync + Clone + 'static {
    fn set(&self, key: String, value: String, ttl: Duration);
    fn get(&self, key: &str) -> Option<String>;
    fn delete(&self, key: &str);
    fn try_set(&self, key: String, value: String, ttl: Duration) -> Result<(), StoreError> {
        self.set(key, value, ttl);
        Ok(())
    }
    fn try_get(&self, key: &str) -> Result<Option<String>, StoreError> {
        Ok(self.get(key))
    }
    fn try_delete(&self, key: &str) -> Result<(), StoreError> {
        self.delete(key);
        Ok(())
    }
    fn claim(&self, key: String, value: String, ttl: Duration) -> Result<bool, StoreError> {
        if self.try_get(&key)?.is_some() {
            return Ok(false);
        }
        self.try_set(key, value, ttl)?;
        Ok(true)
    }
    fn remove_if_value(&self, key: &str, value: &str) -> Result<bool, StoreError> {
        if self.try_get(key)?.as_deref() != Some(value) {
            return Ok(false);
        }
        self.try_delete(key)?;
        Ok(true)
    }
    fn ping(&self) -> Result<(), StoreError> {
        Ok(())
    }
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
    metrics: Arc<observability::ServiceMetrics>,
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
        Self::new_with_metrics(store, Arc::new(observability::ServiceMetrics::default()))
    }

    pub fn new_with_metrics(store: S, metrics: Arc<observability::ServiceMetrics>) -> Self {
        Self {
            store,
            state: Mutex::new(QueueState::default()),
            metrics,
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
                if self
                    .store
                    .try_get(&format!("ticket:{ticket_id}"))
                    .map_err(|error| MatchError::StoreUnavailable(error.0.clone()))?
                    .is_some()
                {
                    return Ok(ticket);
                }
                state.tickets.remove(&ticket_id);
                state.player_tickets.remove(player_id);
                state.queue.retain(|id| id != &ticket_id);
            }
        }
        let request_key = format!("request:{player_id}:{request_id}");
        if let Some(ticket_id) = self
            .store
            .try_get(&request_key)
            .map_err(|error| MatchError::StoreUnavailable(error.0.clone()))?
        {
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
        let ttl = Duration::from_secs(ttl_seconds);
        let player_claimed = self
            .store
            .claim(format!("player:{player_id}"), ticket_id.clone(), ttl)
            .map_err(|error| MatchError::StoreUnavailable(error.0.clone()))?;
        if !player_claimed {
            return Err(MatchError::AlreadyQueued);
        }
        let request_claimed = self
            .store
            .claim(request_key.clone(), ticket_id.clone(), ttl)
            .map_err(|error| MatchError::StoreUnavailable(error.0.clone()))?;
        if !request_claimed {
            let _ = self
                .store
                .remove_if_value(&format!("player:{player_id}"), &ticket_id);
            return Err(MatchError::AlreadyQueued);
        }
        state.tickets.insert(ticket_id.clone(), ticket.clone());
        state
            .player_tickets
            .insert(player_id.to_owned(), ticket_id.clone());
        state.queue.push(ticket_id.clone());
        self.metrics.set_queue_depth(state.queue.len());
        self.store
            .try_set(format!("ticket:{ticket_id}"), ticket_id.clone(), ttl)
            .map_err(|error| MatchError::StoreUnavailable(error.0.clone()))?;
        Ok(ticket)
    }

    pub fn cancel(&self, player_id: &str) -> Result<bool, MatchError> {
        let mut state = self.state.lock().unwrap();
        let Some(ticket_id) = state.player_tickets.remove(player_id) else {
            return Ok(false);
        };
        let ticket = state.tickets.get(&ticket_id).cloned();
        state.queue.retain(|id| id != &ticket_id);
        self.metrics.set_queue_depth(state.queue.len());
        state.tickets.remove(&ticket_id);
        if let Some(ticket) = ticket {
            let _ = self.store.try_delete(&format!(
                "request:{}:{}",
                ticket.player_id, ticket.request_id
            ));
        }
        self.store
            .try_delete(&format!("ticket:{ticket_id}"))
            .map_err(|error| MatchError::StoreUnavailable(error.0.clone()))?;
        self.store
            .remove_if_value(&format!("player:{player_id}"), &ticket_id)
            .map_err(|error| MatchError::StoreUnavailable(error.0.clone()))?;
        Ok(true)
    }

    pub fn ticket(&self, ticket_id: &str) -> Result<MatchTicket, MatchError> {
        let state = self.state.lock().unwrap();
        let ticket = state
            .tickets
            .get(ticket_id)
            .cloned()
            .ok_or(MatchError::NotFound)?;
        drop(state);
        if self
            .store
            .try_get(&format!("ticket:{ticket_id}"))
            .map_err(|error| MatchError::StoreUnavailable(error.0))?
            .is_none()
        {
            return Err(MatchError::Expired);
        }
        Ok(ticket)
    }

    pub fn cancel_ticket(&self, ticket_id: &str) -> Result<bool, MatchError> {
        let player_id = {
            let state = self.state.lock().unwrap();
            state
                .tickets
                .get(ticket_id)
                .map(|ticket| ticket.player_id.clone())
                .ok_or(MatchError::NotFound)?
        };
        self.cancel(&player_id)
    }

    pub fn status(&self, player_id: &str) -> Option<TicketStatus> {
        self.try_status(player_id).ok().flatten()
    }

    pub fn try_status(&self, player_id: &str) -> Result<Option<TicketStatus>, MatchError> {
        let mut state = self.state.lock().unwrap();
        let Some(ticket_id) = state.player_tickets.get(player_id).cloned() else {
            return Ok(None);
        };
        if self
            .store
            .try_get(&format!("ticket:{ticket_id}"))
            .map_err(|error| MatchError::StoreUnavailable(error.0.clone()))?
            .is_none()
        {
            state.player_tickets.remove(player_id);
            state.tickets.remove(&ticket_id);
            state.queue.retain(|id| id != &ticket_id);
            return Ok(None);
        }
        Ok(state
            .tickets
            .get(&ticket_id)
            .map(|ticket| ticket.status.clone()))
    }

    pub fn assign_next(&self) -> Result<Assignment, MatchError> {
        let mut state = self.state.lock().unwrap();
        if state.queue.len() < 2 {
            return Err(MatchError::NotEnoughPlayers);
        }
        let assignment_size = state.queue.len().min(4);
        let ticket_ids = state.queue.drain(..assignment_size).collect::<Vec<_>>();
        self.metrics.set_queue_depth(state.queue.len());
        let started = Instant::now();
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
        self.metrics
            .observe_assignment_latency(started.elapsed().as_millis() as u64);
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
