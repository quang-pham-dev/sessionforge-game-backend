use std::sync::Arc;

use sessionforge_contracts::sessionforge::matchmaking::v1::{
    matchmaking_service_server::{MatchmakingService, MatchmakingServiceServer},
    CancelTicketRequest, CancelTicketResponse, EnqueueRequest, EnqueueResponse, GetTicketRequest,
    GetTicketResponse, MatchTicket as ProtoTicket, TicketStatus as ProtoStatus,
};
use tonic::{Request, Response, Status};

use crate::{redis_store::RedisClient, MatchError, MatchTicket, Matchmaking, TicketStatus};

pub struct MatchmakingGrpcService {
    matchmaking: Arc<Matchmaking<RedisClient>>,
}

impl MatchmakingGrpcService {
    pub fn new(matchmaking: Arc<Matchmaking<RedisClient>>) -> Self {
        Self { matchmaking }
    }

    pub fn into_server(self) -> MatchmakingServiceServer<Self> {
        MatchmakingServiceServer::new(self)
    }
}

#[tonic::async_trait]
impl MatchmakingService for MatchmakingGrpcService {
    async fn enqueue(
        &self,
        request: Request<EnqueueRequest>,
    ) -> Result<Response<EnqueueResponse>, Status> {
        let request = request.into_inner();
        let context = request
            .context
            .ok_or_else(|| Status::invalid_argument("context is required"))?;
        let player_id = non_empty(context.player_id, "player_id")?;
        let request_id = non_empty(context.request_id, "request_id")?;
        let ticket = self
            .matchmaking
            .enqueue(&player_id, &request_id)
            .map_err(map_error)?;
        let _ = self.matchmaking.assign_next();
        let ticket = self.matchmaking.ticket(&ticket.ticket_id).unwrap_or(ticket);
        Ok(Response::new(EnqueueResponse {
            ticket: Some(to_proto(ticket)),
        }))
    }

    async fn get_ticket(
        &self,
        request: Request<GetTicketRequest>,
    ) -> Result<Response<GetTicketResponse>, Status> {
        let request = request.into_inner();
        let ticket = self
            .matchmaking
            .ticket(&request.ticket_id)
            .map_err(map_error)?;
        Ok(Response::new(GetTicketResponse {
            ticket: Some(to_proto(ticket)),
            error: None,
        }))
    }

    async fn cancel_ticket(
        &self,
        request: Request<CancelTicketRequest>,
    ) -> Result<Response<CancelTicketResponse>, Status> {
        let request = request.into_inner();
        self.matchmaking
            .cancel_ticket(&request.ticket_id)
            .map_err(map_error)?;
        Ok(Response::new(CancelTicketResponse {
            ticket: None,
            error: None,
        }))
    }
}

fn non_empty(value: String, name: &str) -> Result<String, Status> {
    if value.trim().is_empty() {
        return Err(Status::invalid_argument(format!("{name} is required")));
    }
    Ok(value)
}

fn to_proto(ticket: MatchTicket) -> ProtoTicket {
    let (status, room_id) = match ticket.status {
        TicketStatus::Queued => (ProtoStatus::Queued, String::new()),
        TicketStatus::Assigned { room_id } => (ProtoStatus::Assigned, room_id),
    };
    ProtoTicket {
        ticket_id: ticket.ticket_id,
        player_id: ticket.player_id,
        game_mode: "coop-dungeon".into(),
        status: status as i32,
        room_id,
        session_endpoint: "ws://sessionforge-session:9000".into(),
    }
}

fn map_error(error: MatchError) -> Status {
    match error {
        MatchError::AlreadyQueued => Status::already_exists("active ticket already exists"),
        MatchError::NotFound => Status::not_found("ticket not found"),
        MatchError::Expired => Status::failed_precondition("ticket expired"),
        MatchError::NotEnoughPlayers => Status::failed_precondition("not enough players"),
        MatchError::StoreUnavailable(_) => Status::unavailable("matchmaking storage unavailable"),
    }
}
