package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"sessionforge/internal/go/clients"
	"sessionforge/internal/go/gateway"
	"sessionforge/internal/go/identity"
)

func main() {
	secret := os.Getenv("SESSIONFORGE_JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("SESSIONFORGE_JWT_SECRET must be at least 32 bytes")
	}
	serviceConfig := clients.ServiceConfigFromEnv()
	identityClient, err := clients.DialIdentity(context.Background(), serviceConfig.IdentityAddress, serviceConfig.CallTimeout)
	if err != nil {
		log.Fatal(err)
	}
	defer identityClient.Close()
	server := gateway.NewServer(
		clients.NewIdentityProvider(identityClient),
		identity.NewTokenManager(secret, "sessionforge-identity", "sessionforge-gateway", time.Hour),
	)
	log.Fatal(http.ListenAndServe(":8080", server.Handler()))
}
