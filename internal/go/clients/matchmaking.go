package clients

import (
	"context"
	"fmt"
	"time"

	commonv1 "sessionforge/internal/go/contracts/sessionforge/common/v1"
	matchmakingv1 "sessionforge/internal/go/contracts/sessionforge/matchmaking/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type MatchmakingClient struct {
	client  matchmakingv1.MatchmakingServiceClient
	conn    *grpc.ClientConn
	timeout time.Duration
}

func DialMatchmaking(ctx context.Context, address string, timeout time.Duration) (*MatchmakingClient, error) {
	if address == "" {
		return nil, fmt.Errorf("matchmaking service address is required")
	}
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := grpc.DialContext(dialCtx, address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, fmt.Errorf("dial matchmaking service: %w", err)
	}
	return &MatchmakingClient{client: matchmakingv1.NewMatchmakingServiceClient(conn), conn: conn, timeout: timeout}, nil
}

func NewMatchmakingClient(client matchmakingv1.MatchmakingServiceClient, timeout time.Duration) *MatchmakingClient {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &MatchmakingClient{client: client, timeout: timeout}
}

func (c *MatchmakingClient) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *MatchmakingClient) Enqueue(ctx context.Context, requestID, playerID, gameMode string) (*matchmakingv1.EnqueueResponse, error) {
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.Enqueue(callCtx, &matchmakingv1.EnqueueRequest{
		Context:  requestContext(requestID, playerID, ""),
		GameMode: gameMode,
	})
}

func (c *MatchmakingClient) GetTicket(ctx context.Context, requestID, playerID, ticketID string) (*matchmakingv1.GetTicketResponse, error) {
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.GetTicket(callCtx, &matchmakingv1.GetTicketRequest{
		Context:  requestContext(requestID, playerID, ""),
		TicketId: ticketID,
	})
}

func (c *MatchmakingClient) CancelTicket(ctx context.Context, requestID, playerID, ticketID string) (*matchmakingv1.CancelTicketResponse, error) {
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.CancelTicket(callCtx, &matchmakingv1.CancelTicketRequest{
		Context:  requestContext(requestID, playerID, ""),
		TicketId: ticketID,
	})
}

func requestContext(requestID, playerID, roomID string) *commonv1.RequestContext {
	return &commonv1.RequestContext{
		RequestId:       requestID,
		PlayerId:        playerID,
		RoomId:          roomID,
		ProtocolVersion: 1,
		SentAt:          timestamppb.Now(),
	}
}
