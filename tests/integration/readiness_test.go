package integration

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

func TestServiceReadinessEndpoints(t *testing.T) {
	if os.Getenv("SESSIONFORGE_READINESS_INTEGRATION") != "1" {
		t.Skip("set SESSIONFORGE_READINESS_INTEGRATION=1 to run against the Compose stack")
	}

	client := &http.Client{Timeout: 3 * time.Second}
	targets := []struct {
		name string
		base string
	}{
		{name: "gateway", base: envOrDefault("SESSIONFORGE_GATEWAY_URL", "http://127.0.0.1:8080")},
		{name: "identity", base: envOrDefault("SESSIONFORGE_IDENTITY_URL", "http://127.0.0.1:8081")},
	}

	for _, target := range targets {
		t.Run(target.name, func(t *testing.T) {
			assertHealth(t, client, target.base, "/health/live")
			assertHealth(t, client, target.base, "/health/ready")
		})
	}

	response, err := client.Get(targets[0].base + "/metrics")
	if err != nil {
		t.Fatalf("gateway metrics request: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("gateway metrics status = %d, want 200", response.StatusCode)
	}
	var metrics map[string]any
	if err := json.NewDecoder(response.Body).Decode(&metrics); err != nil {
		t.Fatalf("decode gateway metrics: %v", err)
	}
	if _, ok := metrics["requests_total"]; !ok {
		t.Fatalf("gateway metrics missing requests_total: %v", metrics)
	}
}

func assertHealth(t *testing.T, client *http.Client, baseURL, path string) {
	t.Helper()
	response, err := client.Get(baseURL + path)
	if err != nil {
		t.Fatalf("%s request: %v", path, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("%s status = %d, want 200; body=%s", path, response.StatusCode, body)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
