package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"google.golang.org/grpc"
	authv1 "sessionforge/internal/go/contracts/sessionforge/auth/v1"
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
	identityService := identity.NewService(repository.Repository, identity.NewPasswordHasher())
	tokens := identity.NewTokenManager(secret, "sessionforge-identity", "sessionforge-gateway", time.Hour)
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
	log.Fatal(http.ListenAndServe(address, server.Handler()))
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
