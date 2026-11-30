package integration

import (
	"context"
	"os"
	"testing"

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
	player, err := service.Register(context.Background(), "integration@example.com", "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Register(context.Background(), player.Email, "correct-horse-battery"); err != identity.ErrDuplicateEmail {
		t.Fatalf("duplicate registration error = %v", err)
	}
	if _, err := service.Login(context.Background(), player.Email, "correct-horse-battery"); err != nil {
		t.Fatalf("login: %v", err)
	}
}
