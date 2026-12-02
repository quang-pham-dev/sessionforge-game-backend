package clients

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
	authv1 "sessionforge/internal/go/contracts/sessionforge/auth/v1"
)

type fakeIdentityClient struct {
	lastRegister *authv1.RegisterRequest
}

func (f *fakeIdentityClient) Register(_ context.Context, request *authv1.RegisterRequest, _ ...grpc.CallOption) (*authv1.RegisterResponse, error) {
	f.lastRegister = request
	return &authv1.RegisterResponse{}, nil
}

func (f *fakeIdentityClient) Login(context.Context, *authv1.LoginRequest, ...grpc.CallOption) (*authv1.LoginResponse, error) {
	return &authv1.LoginResponse{}, nil
}

func (f *fakeIdentityClient) ValidateToken(context.Context, *authv1.ValidateTokenRequest, ...grpc.CallOption) (*authv1.ValidateTokenResponse, error) {
	return &authv1.ValidateTokenResponse{}, nil
}

func (f *fakeIdentityClient) RevokeToken(context.Context, *authv1.RevokeTokenRequest, ...grpc.CallOption) (*authv1.RevokeTokenResponse, error) {
	return &authv1.RevokeTokenResponse{}, nil
}

func TestIdentityClientPropagatesRequestContextAndUsesDeadline(t *testing.T) {
	fake := &fakeIdentityClient{}
	client := NewIdentityClient(fake, time.Second)
	if client.timeout != time.Second {
		t.Fatalf("timeout = %s, want 1s", client.timeout)
	}
	if _, err := client.Register(context.Background(), "req-1", "player", "player@example.com", "password"); err != nil {
		t.Fatalf("register: %v", err)
	}
	if fake.lastRegister.GetRequestId() != "req-1" {
		t.Fatalf("request id = %q, want req-1", fake.lastRegister.GetRequestId())
	}
}
