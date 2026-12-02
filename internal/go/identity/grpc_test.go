package identity

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	authv1 "sessionforge/internal/go/contracts/sessionforge/auth/v1"
)

func TestGRPCServerUsesStableIdentityContract(t *testing.T) {
	service := NewService(NewMemoryRepository(), NewPasswordHasher())
	tokens := NewTokenManager("test-secret-012345678901234567890123", "sessionforge-identity", "sessionforge-gateway", 0)
	server := NewGRPCServer(service, tokens)

	registered, err := server.Register(context.Background(), &authv1.RegisterRequest{
		RequestId: "req-register",
		Email:     "player@example.com",
		Password:  "correct-horse-battery",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if registered.GetAccessToken() == "" || registered.GetIdentity().GetPlayerId() == "" {
		t.Fatalf("incomplete register response: %+v", registered)
	}

	loggedIn, err := server.Login(context.Background(), &authv1.LoginRequest{
		RequestId: "req-login",
		Username:  "player@example.com",
		Password:  "correct-horse-battery",
	})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if loggedIn.GetAccessToken() == "" || loggedIn.GetIdentity().GetPlayerId() != registered.GetIdentity().GetPlayerId() {
		t.Fatalf("identity mismatch: register=%+v login=%+v", registered, loggedIn)
	}
}

func TestGRPCServerValidateAndRevokeToken(t *testing.T) {
	service := NewService(NewMemoryRepository(), NewPasswordHasher())
	tokens := NewTokenManager("test-secret-012345678901234567890123", "sessionforge-identity", "sessionforge-gateway", time.Hour)
	server := NewGRPCServer(service, tokens)
	registered, err := server.Register(context.Background(), &authv1.RegisterRequest{
		RequestId: "req-register",
		Email:     "player@example.com",
		Password:  "correct-horse-battery",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	validated, err := server.ValidateToken(context.Background(), &authv1.ValidateTokenRequest{AccessToken: registered.GetAccessToken()})
	if err != nil || validated.GetIdentity().GetPlayerId() != registered.GetIdentity().GetPlayerId() {
		t.Fatalf("validate token: response=%+v error=%v", validated, err)
	}
	if _, err := server.RevokeToken(context.Background(), &authv1.RevokeTokenRequest{AccessToken: registered.GetAccessToken()}); err != nil {
		t.Fatalf("revoke token: %v", err)
	}
	if _, err := server.ValidateToken(context.Background(), &authv1.ValidateTokenRequest{AccessToken: registered.GetAccessToken()}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("validate revoked token error = %v, want unauthenticated", err)
	}
}
