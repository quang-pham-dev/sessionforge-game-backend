package clients

import (
	"os"
	"strconv"
	"time"
)

type ServiceConfig struct {
	IdentityAddress    string
	MatchmakingAddress string
	SessionAddress     string
	CallTimeout        time.Duration
	RetryBudget        int
}

func ServiceConfigFromEnv() ServiceConfig {
	return ServiceConfig{
		IdentityAddress:    envOrDefault("IDENTITY_GRPC_ADDR", "127.0.0.1:7001"),
		MatchmakingAddress: envOrDefault("MATCHMAKING_GRPC_ADDR", "127.0.0.1:7002"),
		SessionAddress:     envOrDefault("SESSION_GRPC_ADDR", "127.0.0.1:7003"),
		CallTimeout:        durationOrDefault("SERVICE_CALL_TIMEOUT", 2*time.Second),
		RetryBudget:        intOrDefault("SERVICE_RETRY_BUDGET", 1),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func durationOrDefault(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func intOrDefault(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return fallback
	}
	return parsed
}
