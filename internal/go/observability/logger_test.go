package observability

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestLoggerEmitsStableCorrelationFields(t *testing.T) {
	var output bytes.Buffer
	logger := WithFields(NewLogger("gateway", &output), "req-1", "player-1", "room-1", "ticket-1", "event-1", "v1")
	logger.Info("request completed", slog.Int("status", 200))

	var record map[string]any
	if err := json.Unmarshal(output.Bytes(), &record); err != nil {
		t.Fatalf("decode structured log: %v", err)
	}
	for key, want := range map[string]string{
		"service": "gateway", "request_id": "req-1", "player_id": "player-1",
		"room_id": "room-1", "ticket_id": "ticket-1", "event_id": "event-1", "protocol_version": "v1",
	} {
		if got := record[key]; got != want {
			t.Fatalf("log field %s = %v, want %q", key, got, want)
		}
	}
}
