package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"sessionforge/internal/go/gateway"
	"sessionforge/internal/go/identity"
)

func main() {
	if err := identity.ValidateStorageMode(); err != nil {
		log.Fatal(err)
	}
	secret := os.Getenv("SESSIONFORGE_JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("SESSIONFORGE_JWT_SECRET must be at least 32 bytes")
	}
	repository, err := identity.RepositoryFromEnv(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer repository.Close()
	server := gateway.NewServer(
		identity.NewService(repository.Repository, identity.NewPasswordHasher()),
		identity.NewTokenManager(secret, "sessionforge-identity", "sessionforge-gateway", time.Hour),
	)
	log.Fatal(http.ListenAndServe(":8080", server.Handler()))
}
