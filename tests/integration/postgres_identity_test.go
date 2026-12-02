package integration

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"sessionforge/internal/go/database"
	"sessionforge/internal/go/identity"
)

func TestPostgresIdentityRegistrationAndRollback(t *testing.T) {
	if os.Getenv("SESSIONFORGE_POSTGRES_INTEGRATION") != "1" {
		t.Skip("set SESSIONFORGE_POSTGRES_INTEGRATION=1 to run the PostgreSQL integration profile")
	}
	config, err := database.ConfigFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.OpenPostgres(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := database.RunMigrations(context.Background(), db); err != nil {
		t.Fatal(err)
	}

	repository := identity.NewPostgresRepository(db)
	service := identity.NewService(repository, identity.NewPasswordHasher())
	email := fmt.Sprintf("integration-%d@example.com", time.Now().UnixNano())
	player, err := service.Register(context.Background(), email, "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Register(context.Background(), player.Email, "correct-horse-battery"); err != identity.ErrDuplicateEmail {
		t.Fatalf("duplicate registration error = %v", err)
	}
	if _, err := service.Login(context.Background(), player.Email, "correct-horse-battery"); err != nil {
		t.Fatalf("login: %v", err)
	}

	tokens := identity.NewTokenManagerWithRevocationStore(
		"test-secret-012345678901234567890123",
		"sessionforge-identity",
		"sessionforge-gateway",
		time.Hour,
		identity.NewPostgresRevocationStore(db),
	)
	token, err := tokens.Issue(player, time.Now())
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	if err := tokens.RevokeContext(context.Background(), token, time.Now()); err != nil {
		t.Fatalf("revoke token: %v", err)
	}
	if _, err := tokens.ParseContext(context.Background(), token, time.Now()); err != identity.ErrRevokedToken {
		t.Fatalf("parse revoked token error = %v, want %v", err, identity.ErrRevokedToken)
	}
}
