package clients

import (
	"context"
	"fmt"
	"time"

	authv1 "sessionforge/internal/go/contracts/sessionforge/auth/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type IdentityClient struct {
	client  authv1.IdentityServiceClient
	conn    *grpc.ClientConn
	timeout time.Duration
}

func DialIdentity(ctx context.Context, address string, timeout time.Duration) (*IdentityClient, error) {
	if address == "" {
		return nil, fmt.Errorf("identity service address is required")
	}
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := grpc.DialContext(
		dialCtx,
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, fmt.Errorf("dial identity service: %w", err)
	}
	return &IdentityClient{
		client:  authv1.NewIdentityServiceClient(conn),
		conn:    conn,
		timeout: timeout,
	}, nil
}

func NewIdentityClient(client authv1.IdentityServiceClient, timeout time.Duration) *IdentityClient {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &IdentityClient{client: client, timeout: timeout}
}

func (c *IdentityClient) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *IdentityClient) Register(ctx context.Context, requestID, username, email, password string) (*authv1.RegisterResponse, error) {
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.Register(callCtx, &authv1.RegisterRequest{
		RequestId: requestID,
		Username:  username,
		Email:     email,
		Password:  password,
	})
}

func (c *IdentityClient) Login(ctx context.Context, requestID, username, password string) (*authv1.LoginResponse, error) {
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.Login(callCtx, &authv1.LoginRequest{
		RequestId: requestID,
		Username:  username,
		Password:  password,
	})
}
