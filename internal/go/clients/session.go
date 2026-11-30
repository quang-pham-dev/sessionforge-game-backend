package clients

import (
	"context"
	"fmt"
	"time"

	sessionv1 "sessionforge/internal/go/contracts/sessionforge/session/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type SessionClient struct {
	client  sessionv1.SessionServiceClient
	conn    *grpc.ClientConn
	timeout time.Duration
}

func DialSession(ctx context.Context, address string, timeout time.Duration) (*SessionClient, error) {
	if address == "" {
		return nil, fmt.Errorf("session service address is required")
	}
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := grpc.DialContext(dialCtx, address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, fmt.Errorf("dial session service: %w", err)
	}
	return &SessionClient{client: sessionv1.NewSessionServiceClient(conn), conn: conn, timeout: timeout}, nil
}

func NewSessionClient(client sessionv1.SessionServiceClient, timeout time.Duration) *SessionClient {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &SessionClient{client: client, timeout: timeout}
}

func (c *SessionClient) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *SessionClient) GetSessionInfo(ctx context.Context, requestID, playerID, roomID string) (*sessionv1.GetSessionInfoResponse, error) {
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.GetSessionInfo(callCtx, &sessionv1.GetSessionInfoRequest{
		Context: requestContext(requestID, playerID, roomID),
		RoomId:  roomID,
	})
}
