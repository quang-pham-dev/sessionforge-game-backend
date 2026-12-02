package identity

import (
	"context"
	"errors"
	"os"

	"sessionforge/internal/go/database"
)

type RepositoryHandle struct {
	Repository  Repository
	Revocations RevocationStore
	Close       func() error
}

func RepositoryFromEnv(ctx context.Context) (RepositoryHandle, error) {
	if os.Getenv("IDENTITY_STORAGE") == "memory" {
		return RepositoryHandle{Repository: NewMemoryRepository(), Revocations: NewMemoryRevocationStore(), Close: func() error { return nil }}, nil
	}
	config, err := database.ConfigFromEnv()
	if err != nil {
		return RepositoryHandle{}, err
	}
	db, err := database.OpenPostgres(ctx, config)
	if err != nil {
		return RepositoryHandle{}, err
	}
	if err := database.RunMigrations(ctx, db); err != nil {
		_ = db.Close()
		return RepositoryHandle{}, err
	}
	return RepositoryHandle{Repository: NewPostgresRepository(db), Revocations: NewPostgresRevocationStore(db), Close: db.Close}, nil
}

func ValidateStorageMode() error {
	mode := os.Getenv("IDENTITY_STORAGE")
	if mode != "" && mode != "memory" && mode != "postgres" {
		return errors.New("IDENTITY_STORAGE must be memory or postgres")
	}
	return nil
}
