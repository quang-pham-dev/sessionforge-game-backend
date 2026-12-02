package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"golang.org/x/net/websocket"
	"sessionforge/internal/go/database"
)

func TestDockerCoOpDungeonFlow(t *testing.T) {
	if os.Getenv("SESSIONFORGE_COOP_DUNGEON_INTEGRATION") != "1" {
		t.Skip("set SESSIONFORGE_COOP_DUNGEON_INTEGRATION=1 to run against the Docker Compose stack")
	}

	baseURL := envOrDefault("SESSIONFORGE_GATEWAY_URL", "http://127.0.0.1:8080")
	sessionURL := envOrDefault("SESSIONFORGE_SESSION_URL", "ws://127.0.0.1:9000")
	resetCoOpTerminalEvent(t)
	suffix := time.Now().UnixNano()
	first := registerPlayer(t, baseURL, fmt.Sprintf("coop-a-%d@example.com", suffix))
	second := registerPlayer(t, baseURL, fmt.Sprintf("coop-b-%d@example.com", suffix))

	firstTicket := enqueueTicket(t, baseURL, first, "coop-a")
	secondTicket := enqueueTicket(t, baseURL, second, "coop-b")
	firstTicket = waitForAssignedTicket(t, baseURL, first, firstTicket)
	secondTicket = waitForAssignedTicket(t, baseURL, second, secondTicket)
	if firstTicket.RoomID == "" || firstTicket.RoomID != secondTicket.RoomID {
		t.Fatalf("players were not assigned to the same room: first=%+v second=%+v", firstTicket, secondTicket)
	}

	firstSocket, firstReconnect := joinSession(t, sessionURL, first, firstTicket.RoomID)
	defer firstSocket.Close()
	secondSocket, _ := joinSession(t, sessionURL, second, secondTicket.RoomID)
	defer secondSocket.Close()

	firstSocket.Close()
	time.Sleep(100 * time.Millisecond)
	reconnected, _ := joinSessionWithReconnect(t, sessionURL, first, firstTicket.RoomID, firstReconnect)
	defer reconnected.Close()

	sendSessionFrame(t, reconnected, map[string]any{
		"type": "move", "sequence": 0, "dx": 9, "dy": 0,
	})
	invalid := receiveSessionFrame(t, reconnected)
	if invalid["type"] != "error" || invalid["code"] != "invalid_command" {
		t.Fatalf("invalid command response = %v", invalid)
	}

	sendSessionFrame(t, reconnected, map[string]any{
		"type": "attack", "sequence": 0, "enemy_id": 1, "damage": 100,
	})
	finished := receiveUntilType(t, reconnected, "finished")
	if finished["event_id"] == "" {
		t.Fatalf("finished frame has no event ID: %v", finished)
	}

	assertDurableRewards(t, first.PlayerID, second.PlayerID)
}

func resetCoOpTerminalEvent(t *testing.T) {
	t.Helper()
	config, err := database.ConfigFromEnv()
	if err != nil {
		t.Fatalf("database config: %v", err)
	}
	db, err := database.OpenPostgres(context.Background(), config)
	if err != nil {
		t.Fatalf("open database for integration cleanup: %v", err)
	}
	defer db.Close()
	if _, err := db.ExecContext(context.Background(),
		`DELETE FROM processed_game_events WHERE event_id = $1`,
		"room-1:terminal:v1"); err != nil {
		t.Fatalf("reset co-op terminal event: %v", err)
	}
}

func joinSession(t *testing.T, endpoint string, player playerAuth, roomID string) (*websocket.Conn, string) {
	t.Helper()
	return joinSessionWithReconnect(t, endpoint, player, roomID, "")
}

func joinSessionWithReconnect(t *testing.T, endpoint string, player playerAuth, roomID, reconnectToken string) (*websocket.Conn, string) {
	t.Helper()
	config, err := websocket.NewConfig(endpoint, "http://127.0.0.1")
	if err != nil {
		t.Fatalf("session websocket config: %v", err)
	}
	socket, err := websocket.DialConfig(config)
	if err != nil {
		t.Fatalf("dial session websocket: %v", err)
	}
	sendSessionFrame(t, socket, map[string]any{
		"type": "auth", "protocol_version": 1,
		"player_id": player.PlayerID, "access_token": player.Token,
	})
	if frame := receiveSessionFrame(t, socket); frame["type"] != "authenticated" {
		t.Fatalf("authentication frame = %v", frame)
	}
	join := map[string]any{"type": "join", "room_id": roomID}
	if reconnectToken != "" {
		join["reconnect_token"] = reconnectToken
	}
	sendSessionFrame(t, socket, join)
	joined := receiveSessionFrame(t, socket)
	if joined["type"] != "joined" {
		t.Fatalf("join frame = %v", joined)
	}
	token, ok := joined["reconnect_token"].(string)
	if !ok || token == "" {
		t.Fatalf("join frame has no reconnect token: %v", joined)
	}
	return socket, token
}

func sendSessionFrame(t *testing.T, socket *websocket.Conn, frame map[string]any) {
	t.Helper()
	payload, err := json.Marshal(frame)
	if err != nil {
		t.Fatalf("marshal session frame: %v", err)
	}
	if err := websocket.Message.Send(socket, string(payload)); err != nil {
		t.Fatalf("send session frame: %v", err)
	}
}

func receiveSessionFrame(t *testing.T, socket *websocket.Conn) map[string]any {
	t.Helper()
	var payload string
	if err := websocket.Message.Receive(socket, &payload); err != nil {
		t.Fatalf("receive session frame: %v", err)
	}
	var frame map[string]any
	if err := json.Unmarshal([]byte(payload), &frame); err != nil {
		t.Fatalf("decode session frame: %v", err)
	}
	return frame
}

func receiveUntilType(t *testing.T, socket *websocket.Conn, expected string) map[string]any {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	_ = socket.SetReadDeadline(deadline)
	for {
		frame := receiveSessionFrame(t, socket)
		if frame["type"] == expected {
			return frame
		}
	}
}

func assertDurableRewards(t *testing.T, playerIDs ...string) {
	t.Helper()
	config, err := database.ConfigFromEnv()
	if err != nil {
		t.Fatalf("database config: %v", err)
	}
	db, err := database.OpenPostgres(context.Background(), config)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		ready := true
		for _, playerID := range playerIDs {
			var xp, points int64
			err := db.QueryRow(`
				SELECT p.xp, w.reward_points
				FROM player_progression p
				JOIN player_wallets w ON w.player_id = p.player_id
				WHERE p.player_id = $1`, playerID).Scan(&xp, &points)
			if err != nil && err != sql.ErrNoRows {
				t.Fatalf("query durable reward for %s: %v", playerID, err)
			}
			if err == sql.ErrNoRows || xp < 50 || points < 100 {
				ready = false
			}
		}
		if ready {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	t.Fatalf("durable rewards were not applied for players %v", playerIDs)
}
