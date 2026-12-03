package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	matchmakingv1 "sessionforge/internal/go/contracts/sessionforge/matchmaking/v1"
	sessionv1 "sessionforge/internal/go/contracts/sessionforge/session/v1"
	"sessionforge/internal/go/identity"
	"sessionforge/internal/go/observability"
)

type Server struct {
	identity    credentialService
	tokens      *identity.TokenManager
	authority   tokenAuthority
	matchmaking matchmakingService
	session     sessionService
	authLimiter *authRateLimiter
}

type credentialService interface {
	Register(context.Context, string, string) (identity.Identity, error)
	Login(context.Context, string, string) (identity.Identity, error)
}

type tokenAuthority interface {
	ValidateToken(context.Context, string, string) (identity.TokenClaims, error)
	RevokeToken(context.Context, string, string) error
}

type localTokenAuthority struct{ tokens *identity.TokenManager }

func (a localTokenAuthority) ValidateToken(_ context.Context, _ string, token string) (identity.TokenClaims, error) {
	return a.tokens.Parse(token, time.Now())
}

func (a localTokenAuthority) RevokeToken(_ context.Context, _ string, token string) error {
	return a.tokens.Revoke(token, time.Now())
}

func NewServer(identityService credentialService, tokens *identity.TokenManager) *Server {
	return &Server{identity: identityService, tokens: tokens, authority: localTokenAuthority{tokens: tokens}, authLimiter: newAuthRateLimiter(10, time.Minute)}
}

type matchmakingService interface {
	Enqueue(context.Context, string, string, string) (*matchmakingv1.EnqueueResponse, error)
	GetTicket(context.Context, string, string, string) (*matchmakingv1.GetTicketResponse, error)
	CancelTicket(context.Context, string, string, string) (*matchmakingv1.CancelTicketResponse, error)
}

type sessionService interface {
	GetSessionInfo(context.Context, string, string, string) (*sessionv1.GetSessionInfoResponse, error)
}

func NewDistributedServer(
	identityService credentialService,
	tokens *identity.TokenManager,
	matchmakingClient matchmakingService,
	sessionClient sessionService,
) *Server {
	return NewDistributedServerWithAuthLimit(identityService, tokens, matchmakingClient, sessionClient, 10)
}

func NewDistributedServerWithAuthLimit(
	identityService credentialService,
	tokens *identity.TokenManager,
	matchmakingClient matchmakingService,
	sessionClient sessionService,
	authLimit int,
) *Server {
	authority, ok := identityService.(tokenAuthority)
	if !ok {
		authority = localTokenAuthority{tokens: tokens}
	}
	return &Server{
		identity:    identityService,
		tokens:      tokens,
		authority:   authority,
		matchmaking: matchmakingClient,
		session:     sessionClient,
		authLimiter: newAuthRateLimiter(authLimit, time.Minute),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	metrics := observability.NewMetrics()
	mux.HandleFunc("GET /health/live", healthLive)
	mux.HandleFunc("GET /health/ready", healthReady)
	mux.Handle("GET /metrics", metrics.Handler())
	mux.HandleFunc("POST /api/v1/auth/register", s.register)
	mux.HandleFunc("POST /api/v1/auth/login", s.login)
	mux.Handle("POST /api/v1/auth/logout", s.requireAuth(http.HandlerFunc(s.logout)))
	mux.Handle("GET /api/v1/auth/me", s.requireAuth(http.HandlerFunc(s.me)))
	mux.Handle("POST /api/v1/matchmaking/tickets", s.requireAuth(http.HandlerFunc(s.enqueueTicket)))
	mux.Handle("GET /api/v1/matchmaking/tickets/{ticketID}", s.requireAuth(http.HandlerFunc(s.getTicket)))
	mux.Handle("DELETE /api/v1/matchmaking/tickets/{ticketID}", s.requireAuth(http.HandlerFunc(s.cancelTicket)))
	mux.Handle("GET /api/v1/sessions/{roomID}", s.requireAuth(http.HandlerFunc(s.getSessionInfo)))
	return requestID(observability.TracePropagation(metrics.Middleware(mux)))
}

func healthLive(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "live"})
}

func healthReady(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	PlayerID    string `json:"player_id"`
	Role        string `json:"role"`
}

type matchmakingRequest struct {
	GameMode string `json:"game_mode"`
}

type ticketResponse struct {
	TicketID        string `json:"ticket_id"`
	PlayerID        string `json:"player_id"`
	GameMode        string `json:"game_mode"`
	Status          string `json:"status"`
	RoomID          string `json:"room_id,omitempty"`
	SessionEndpoint string `json:"session_endpoint,omitempty"`
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if !s.authLimiter.allow(authClientKey(r), time.Now()) {
		writeError(w, http.StatusTooManyRequests, "too many authentication attempts")
		return
	}
	var input credentialsRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	player, err := s.identity.Register(r.Context(), input.Email, input.Password)
	if err != nil {
		if errors.Is(err, identity.ErrDuplicateEmail) {
			writeError(w, http.StatusConflict, "email is already registered")
			return
		}
		if errors.Is(err, identity.ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, "invalid registration input")
			return
		}
		writeError(w, http.StatusInternalServerError, "registration failed")
		return
	}
	token, err := s.tokens.Issue(player, time.Now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "registration failed")
		return
	}
	writeJSON(w, http.StatusCreated, authResponse{AccessToken: token, TokenType: "Bearer", PlayerID: player.ID, Role: player.Role})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if !s.authLimiter.allow(authClientKey(r), time.Now()) {
		writeError(w, http.StatusTooManyRequests, "too many authentication attempts")
		return
	}
	var input credentialsRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	player, err := s.identity.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		if errors.Is(err, identity.ErrInvalidCredentials) {
			writeError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		writeError(w, http.StatusInternalServerError, "login failed")
		return
	}
	token, err := s.tokens.Issue(player, time.Now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "login failed")
		return
	}
	writeJSON(w, http.StatusOK, authResponse{AccessToken: token, TokenType: "Bearer", PlayerID: player.ID, Role: player.Role})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerToken(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if err := s.authority.RevokeToken(r.Context(), r.Header.Get("X-Request-ID"), token); err != nil {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"player_id": claims.Subject, "role": claims.Role})
}

func (s *Server) enqueueTicket(w http.ResponseWriter, r *http.Request) {
	if s.matchmaking == nil {
		writeError(w, http.StatusServiceUnavailable, "matchmaking service unavailable")
		return
	}
	var input matchmakingRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	claims, _ := claimsFromContext(r.Context())
	response, err := s.matchmaking.Enqueue(r.Context(), r.Header.Get("X-Request-ID"), claims.Subject, input.GameMode)
	if err != nil {
		writeDownstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, toTicketResponse(response.GetTicket()))
}

func (s *Server) getTicket(w http.ResponseWriter, r *http.Request) {
	if s.matchmaking == nil {
		writeError(w, http.StatusServiceUnavailable, "matchmaking service unavailable")
		return
	}
	claims, _ := claimsFromContext(r.Context())
	response, err := s.matchmaking.GetTicket(r.Context(), r.Header.Get("X-Request-ID"), claims.Subject, r.PathValue("ticketID"))
	if err != nil {
		writeDownstreamError(w, err)
		return
	}
	if response.GetTicket() == nil {
		writeError(w, http.StatusNotFound, "ticket not found")
		return
	}
	writeJSON(w, http.StatusOK, toTicketResponse(response.GetTicket()))
}

func (s *Server) cancelTicket(w http.ResponseWriter, r *http.Request) {
	if s.matchmaking == nil {
		writeError(w, http.StatusServiceUnavailable, "matchmaking service unavailable")
		return
	}
	claims, _ := claimsFromContext(r.Context())
	response, err := s.matchmaking.CancelTicket(r.Context(), r.Header.Get("X-Request-ID"), claims.Subject, r.PathValue("ticketID"))
	if err != nil {
		writeDownstreamError(w, err)
		return
	}
	if response.GetTicket() == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, toTicketResponse(response.GetTicket()))
}

func (s *Server) getSessionInfo(w http.ResponseWriter, r *http.Request) {
	if s.session == nil {
		writeError(w, http.StatusServiceUnavailable, "session service unavailable")
		return
	}
	claims, _ := claimsFromContext(r.Context())
	response, err := s.session.GetSessionInfo(r.Context(), r.Header.Get("X-Request-ID"), claims.Subject, r.PathValue("roomID"))
	if err != nil {
		writeDownstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func toTicketResponse(ticket *matchmakingv1.MatchTicket) ticketResponse {
	if ticket == nil {
		return ticketResponse{}
	}
	return ticketResponse{
		TicketID:        ticket.GetTicketId(),
		PlayerID:        ticket.GetPlayerId(),
		GameMode:        ticket.GetGameMode(),
		Status:          ticket.GetStatus().String(),
		RoomID:          ticket.GetRoomId(),
		SessionEndpoint: ticket.GetSessionEndpoint(),
	}
}

func writeDownstreamError(w http.ResponseWriter, err error) {
	switch status.Code(err) {
	case codes.InvalidArgument:
		writeError(w, http.StatusBadRequest, "invalid matchmaking request")
	case codes.AlreadyExists:
		writeError(w, http.StatusConflict, "active matchmaking ticket already exists")
	case codes.NotFound:
		writeError(w, http.StatusNotFound, "ticket not found")
	case codes.Unavailable, codes.DeadlineExceeded:
		writeError(w, http.StatusServiceUnavailable, "downstream service unavailable")
	default:
		writeError(w, http.StatusBadGateway, "downstream service failed")
	}
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		claims, err := s.authority.ValidateToken(r.Context(), r.Header.Get("X-Request-ID"), token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		ctx := context.WithValue(r.Context(), claimsKey{}, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func bearerToken(r *http.Request) (string, bool) {
	const prefix = "Bearer "
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, prefix) {
		return "", false
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	return token, token != ""
}

type claimsKey struct{}

func claimsFromContext(ctx context.Context) (identity.TokenClaims, bool) {
	claims, ok := ctx.Value(claimsKey{}).(identity.TokenClaims)
	return claims, ok
}

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := strings.TrimSpace(r.Header.Get("X-Request-ID"))
		if requestID == "" || len(requestID) > 128 {
			requestID = newRequestID()
		}
		w.Header().Set("X-Request-ID", requestID)
		next.ServeHTTP(w, r)
	})
}

func newRequestID() string { return time.Now().UTC().Format("20060102T150405.000000000Z07:00") }

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
