package load

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"
)

type player struct {
	Token    string `json:"access_token"`
	PlayerID string `json:"player_id"`
}

type ticket struct {
	TicketID string `json:"ticket_id"`
	Status   string `json:"status"`
	RoomID   string `json:"room_id"`
}

// TestDockerRoomLoad measures gateway and matchmaking behavior for many small
// rooms. It is opt-in because it creates real database records and queue work.
func TestDockerRoomLoad(t *testing.T) {
	if os.Getenv("SESSIONFORGE_ROOM_LOAD_INTEGRATION") != "1" {
		t.Skip("set SESSIONFORGE_ROOM_LOAD_INTEGRATION=1 to run against Docker Compose")
	}

	baseURL := os.Getenv("SESSIONFORGE_GATEWAY_URL")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8080"
	}
	rooms := envInt("SESSIONFORGE_ROOM_LOAD_ROOMS", 8)
	if rooms < 1 {
		t.Fatal("SESSIONFORGE_ROOM_LOAD_ROOMS must be positive")
	}

	started := time.Now()
	players := make([]player, rooms*2)
	// Registration is setup work. Keep it sequential so PBKDF2 does not mask
	// the room-load signal by exhausting the gateway's CPU cap.
	for index := range players {
		result, err := register(baseURL, fmt.Sprintf("room-load-%d-%d@example.com", time.Now().UnixNano(), index))
		if err != nil {
			t.Fatal(err)
		}
		players[index] = result
	}

	tickets := make([]ticket, len(players))
	for index, player := range players {
		result, err := enqueue(baseURL, player, fmt.Sprintf("room-load-request-%d", index))
		if err != nil {
			t.Fatal(err)
		}
		tickets[index] = result
	}

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		assigned := true
		for index := range tickets {
			current, err := status(baseURL, players[index], tickets[index].TicketID)
			if err != nil {
				t.Fatal(err)
			}
			tickets[index] = current
			assigned = assigned && current.Status == "TICKET_STATUS_ASSIGNED"
		}
		if assigned {
			if uniqueRooms(tickets) != rooms {
				t.Fatalf("expected %d rooms, got %d assignments: %+v", rooms, uniqueRooms(tickets), tickets)
			}
			t.Logf("rooms=%d players=%d elapsed=%s", rooms, len(players), time.Since(started).Round(time.Millisecond))
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("timed out assigning %d rooms", rooms)
}

func register(baseURL, email string) (player, error) {
	payload, _ := json.Marshal(map[string]string{"email": email, "password": "correct-horse-battery"})
	response, err := http.Post(baseURL+"/api/v1/auth/register", "application/json", bytes.NewReader(payload))
	if err != nil {
		return player{}, fmt.Errorf("register: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(response.Body)
		return player{}, fmt.Errorf("register status = %d body=%s", response.StatusCode, body)
	}
	var result player
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return player{}, fmt.Errorf("decode register: %w", err)
	}
	return result, nil
}

func enqueue(baseURL string, player player, requestID string) (ticket, error) {
	request, err := http.NewRequest(http.MethodPost, baseURL+"/api/v1/matchmaking/tickets", bytes.NewBufferString(`{"game_mode":"coop-dungeon"}`))
	if err != nil {
		return ticket{}, err
	}
	request.Header.Set("Authorization", "Bearer "+player.Token)
	request.Header.Set("X-Request-ID", requestID)
	request.Header.Set("Content-Type", "application/json")
	return doTicketRequest(request, http.StatusAccepted)
}

func status(baseURL string, player player, ticketID string) (ticket, error) {
	request, err := http.NewRequest(http.MethodGet, baseURL+"/api/v1/matchmaking/tickets/"+ticketID, nil)
	if err != nil {
		return ticket{}, err
	}
	request.Header.Set("Authorization", "Bearer "+player.Token)
	return doTicketRequest(request, http.StatusOK)
}

func doTicketRequest(request *http.Request, expectedStatus int) (ticket, error) {
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return ticket{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != expectedStatus {
		return ticket{}, fmt.Errorf("ticket request status = %d, want %d", response.StatusCode, expectedStatus)
	}
	var result ticket
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return ticket{}, err
	}
	return result, nil
}

func uniqueRooms(tickets []ticket) int {
	rooms := make(map[string]struct{}, len(tickets))
	for _, current := range tickets {
		if current.RoomID != "" {
			rooms[current.RoomID] = struct{}{}
		}
	}
	return len(rooms)
}

func envInt(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
