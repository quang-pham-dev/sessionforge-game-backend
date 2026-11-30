package identity

import (
	"context"
	"testing"
)

func TestRepositoryFromEnvUsesMemoryOnlyWhenExplicitlyRequested(t *testing.T) {
	t.Setenv("IDENTITY_STORAGE", "memory")
	handle, err := RepositoryFromEnv(context.Background())
	if err != nil {
		t.Fatalf("RepositoryFromEnv: %v", err)
	}
	defer handle.Close()
	if handle.Repository == nil {
		t.Fatal("memory repository is nil")
	}
}

func TestValidateStorageModeRejectsUnknownMode(t *testing.T) {
	t.Setenv("IDENTITY_STORAGE", "sqlite")
	if err := ValidateStorageMode(); err == nil {
		t.Fatal("unknown storage mode was accepted")
	}
}
