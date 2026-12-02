package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"
)

func TestDistributedServiceFlow(t *testing.T) {
	if os.Getenv("SESSIONFORGE_SERVICE_FLOW_INTEGRATION") != "1" {
		t.Skip("set SESSIONFORGE_SERVICE_FLOW_INTEGRATION=1 to run against the Compose service flow")
	}
	baseURL := os.Getenv("SESSIONFORGE_GATEWAY_URL")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8080"
	}

	suffix := time.Now().UnixNano()
	first := registerPlayer(t, baseURL, fmt.Sprintf("flow-player-a-%d@example.com", suffix))
	second := registerPlayer(t, baseURL, fmt.Sprintf("flow-player-b-%d@example.com", suffix))

	firstTicket := enqueueTicket(t, baseURL, first, "request-flow-a")
	secondTicket := enqueueTicket(t, baseURL, second, "request-flow-b")
	firstTicket = waitForAssignedTicket(t, baseURL, first, firstTicket)
	secondTicket = waitForAssignedTicket(t, baseURL, second, secondTicket)
	if firstTicket.RoomID == "" || firstTicket.SessionEndpoint == "" {
		t.Fatalf("assignment missing room/session metadata: %+v", firstTicket)
	}

	request, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/sessions/%s", baseURL, firstTicket.RoomID), nil)
	if err != nil {
		t.Fatalf("session info request: %v", err)
	}
	request.Header.Set("Authorization", "Bearer "+first.Token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("session info: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("session info status = %d, want 200", response.StatusCode)
	}
}

type playerAuth struct {
	Token    string `json:"access_token"`
	PlayerID string `json:"player_id"`
}

type ticket struct {
	TicketID        string `json:"ticket_id"`
	Status          string `json:"status"`
	RoomID          string `json:"room_id"`
	SessionEndpoint string `json:"session_endpoint"`
}

func registerPlayer(t *testing.T, baseURL, email string) playerAuth {
	t.Helper()
	payload := map[string]string{"email": email, "password": "correct-horse-battery"}
	body, _ := json.Marshal(payload)
	response, err := http.Post(baseURL+"/api/v1/auth/register", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("register %s: %v", email, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("register %s status = %d, want 201", email, response.StatusCode)
	}
	var result playerAuth
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("decode register %s: %v", email, err)
	}
	return result
}

func waitForAssignedTicket(t *testing.T, baseURL string, player playerAuth, initial ticket) ticket {
	t.Helper()
	if initial.TicketID == "" {
		t.Fatalf("enqueue response did not include ticket ID: %+v", initial)
	}
	for attempt := 0; attempt < 20; attempt++ {
		current := getTicket(t, baseURL, player, initial.TicketID)
		if current.Status == "TICKET_STATUS_ASSIGNED" {
			return current
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("ticket was not assigned: %+v", initial)
	return ticket{}
}

func getTicket(t *testing.T, baseURL string, player playerAuth, ticketID string) ticket {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/matchmaking/tickets/%s", baseURL, ticketID), nil)
	if err != nil {
		t.Fatalf("get ticket request: %v", err)
	}
	request.Header.Set("Authorization", "Bearer "+player.Token)
	request.Header.Set("X-Request-ID", "request-flow-status")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("get ticket: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("get ticket status = %d, want 200", response.StatusCode)
	}
	var result ticket
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("decode ticket status: %v", err)
	}
	return result
}

func enqueueTicket(t *testing.T, baseURL string, player playerAuth, requestID string) ticket {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, baseURL+"/api/v1/matchmaking/tickets", bytes.NewBufferString(`{"game_mode":"coop-dungeon"}`))
	if err != nil {
		t.Fatalf("enqueue request: %v", err)
	}
	request.Header.Set("Authorization", "Bearer "+player.Token)
	request.Header.Set("X-Request-ID", requestID)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("enqueue status = %d, want 202", response.StatusCode)
	}
	var result ticket
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("decode ticket: %v", err)
	}
	return result
}
