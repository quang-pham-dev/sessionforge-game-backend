package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	authv1 "sessionforge/internal/go/contracts/sessionforge/auth/v1"
	"sessionforge/internal/go/gateway"
	"sessionforge/internal/go/identity"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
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
	identityService := identity.NewService(repository.Repository, identity.NewPasswordHasher())
	tokens := identity.NewTokenManagerWithRevocationStore(secret, "sessionforge-identity", "sessionforge-gateway", time.Hour, repository.Revocations)
	server := gateway.NewServer(identityService, tokens)
	grpcServer := grpc.NewServer()
	authv1.RegisterIdentityServiceServer(grpcServer, identity.NewGRPCServer(identityService, tokens))
	grpcListener, err := net.Listen("tcp", envOrDefault("IDENTITY_GRPC_ADDR", ":7001"))
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		log.Printf("identity gRPC service listening on %s", grpcListener.Addr())
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Printf("identity gRPC service stopped: %v", err)
		}
	}()
	address := ":" + envOrDefault("IDENTITY_HTTP_PORT", "8081")
	log.Printf("identity service listening on %s", address)
	httpServer := &http.Server{Addr: address, Handler: server.Handler()}
	go func() {
		<-ctx.Done()
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownContext); err != nil {
			log.Printf("identity HTTP graceful shutdown failed: %v", err)
		}
		grpcServer.GracefulStop()
	}()
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
