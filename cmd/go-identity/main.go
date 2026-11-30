package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"sessionforge/internal/go/gateway"
	"sessionforge/internal/go/identity"
)

func main() {
	secret := os.Getenv("SESSIONFORGE_JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("SESSIONFORGE_JWT_SECRET must be at least 32 bytes")
	}
	server := gateway.NewServer(
		identity.NewService(identity.NewMemoryRepository(), identity.NewPasswordHasher()),
		identity.NewTokenManager(secret, "sessionforge-identity", "sessionforge-gateway", time.Hour),
	)
	address := ":" + envOrDefault("IDENTITY_HTTP_PORT", "8081")
	log.Printf("identity service listening on %s", address)
	log.Fatal(http.ListenAndServe(address, server.Handler()))
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
