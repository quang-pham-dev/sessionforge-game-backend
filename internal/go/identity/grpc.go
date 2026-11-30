package identity

import (
	"context"
	"errors"
	"strings"
	"time"

	authv1 "sessionforge/internal/go/contracts/sessionforge/auth/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCServer struct {
	authv1.UnimplementedIdentityServiceServer
	service *Service
	tokens  *TokenManager
}

func NewGRPCServer(service *Service, tokens *TokenManager) *GRPCServer {
	return &GRPCServer{service: service, tokens: tokens}
}

func (s *GRPCServer) Register(ctx context.Context, request *authv1.RegisterRequest) (*authv1.RegisterResponse, error) {
	player, err := s.service.Register(ctx, request.GetEmail(), request.GetPassword())
	if err != nil {
		return nil, mapIdentityError(err)
	}
	return s.response(player, request.GetRequestId(), time.Now())
}

func (s *GRPCServer) Login(ctx context.Context, request *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	email := strings.TrimSpace(request.GetUsername())
	player, err := s.service.Login(ctx, email, request.GetPassword())
	if err != nil {
		return nil, mapIdentityError(err)
	}
	token, err := s.tokens.Issue(player, time.Now())
	if err != nil {
		return nil, status.Error(codes.Internal, "token issuance failed")
	}
	return &authv1.LoginResponse{
		AccessToken:   token,
		Identity:      playerMessage(player),
		ExpiresAtUnix: time.Now().Add(s.tokens.ttl).Unix(),
	}, nil
}

func (s *GRPCServer) response(player Identity, _ string, now time.Time) (*authv1.RegisterResponse, error) {
	token, err := s.tokens.Issue(player, now)
	if err != nil {
		return nil, status.Error(codes.Internal, "token issuance failed")
	}
	return &authv1.RegisterResponse{
		AccessToken:   token,
		Identity:      playerMessage(player),
		ExpiresAtUnix: now.Add(s.tokens.ttl).Unix(),
	}, nil
}

func playerMessage(player Identity) *authv1.PlayerIdentity {
	return &authv1.PlayerIdentity{PlayerId: player.ID, Username: player.Email, Role: player.Role}
}

func mapIdentityError(err error) error {
	switch {
	case errors.Is(err, ErrDuplicateEmail):
		return status.Error(codes.AlreadyExists, "email is already registered")
	case errors.Is(err, ErrInvalidInput):
		return status.Error(codes.InvalidArgument, "invalid registration input")
	case errors.Is(err, ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, "invalid credentials")
	default:
		return status.Error(codes.Internal, "identity operation failed")
	}
}
