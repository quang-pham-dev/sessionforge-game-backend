package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"sessionforge/internal/go/clients"
	"sessionforge/internal/go/gateway"
	"sessionforge/internal/go/identity"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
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
	matchmakingClient, err := clients.DialMatchmaking(context.Background(), serviceConfig.MatchmakingAddress, serviceConfig.CallTimeout)
	if err != nil {
		log.Fatal(err)
	}
	defer matchmakingClient.Close()
	sessionClient, err := clients.DialSession(context.Background(), serviceConfig.SessionAddress, serviceConfig.CallTimeout)
	if err != nil {
		log.Fatal(err)
	}
	defer sessionClient.Close()
	authLimit := 10
	if configuredLimit, err := strconv.Atoi(os.Getenv("SESSIONFORGE_AUTH_RATE_LIMIT")); err == nil && configuredLimit > 0 {
		authLimit = configuredLimit
	}
	server := gateway.NewDistributedServerWithAuthLimit(
		clients.NewIdentityProvider(identityClient),
		identity.NewTokenManager(secret, "sessionforge-identity", "sessionforge-gateway", time.Hour),
		matchmakingClient,
		sessionClient,
		authLimit,
	)
	httpServer := &http.Server{Addr: ":8080", Handler: server.Handler()}
	go func() {
		<-ctx.Done()
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownContext); err != nil {
			log.Printf("gateway HTTP graceful shutdown failed: %v", err)
		}
	}()
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
