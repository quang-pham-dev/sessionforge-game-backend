use sessionforge_contracts::sessionforge::session::v1::{
    session_service_server::{SessionService, SessionServiceServer},
    GetSessionInfoRequest, GetSessionInfoResponse,
};
use tonic::{Request, Response, Status};

pub struct SessionGrpcService {
    endpoint: String,
    max_players: u32,
}

impl SessionGrpcService {
    pub fn new(endpoint: impl Into<String>, max_players: u32) -> Self {
        Self {
            endpoint: endpoint.into(),
            max_players,
        }
    }

    pub fn into_server(self) -> SessionServiceServer<Self> {
        SessionServiceServer::new(self)
    }
}

#[tonic::async_trait]
impl SessionService for SessionGrpcService {
    async fn get_session_info(
        &self,
        request: Request<GetSessionInfoRequest>,
    ) -> Result<Response<GetSessionInfoResponse>, Status> {
        let room_id = request.into_inner().room_id;
        if room_id.trim().is_empty() {
            return Err(Status::invalid_argument("room_id is required"));
        }
        Ok(Response::new(GetSessionInfoResponse {
            room_id,
            endpoint: self.endpoint.clone(),
            max_players: self.max_players,
        }))
    }
}
