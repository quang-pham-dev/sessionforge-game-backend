package database

import (
	"context"
	"testing"
	"time"
)

func TestConfigFromEnvRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := ConfigFromEnv(); err == nil {
		t.Fatal("ConfigFromEnv accepted an empty DATABASE_URL")
	}
}

func TestConfigFromEnvUsesSafePoolDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://sessionforge:dev@localhost/sessionforge")
	t.Setenv("DB_MAX_OPEN_CONNS", "")
	t.Setenv("DB_MAX_IDLE_CONNS", "")
	t.Setenv("DB_CONN_MAX_LIFETIME", "")

	config, err := ConfigFromEnv()
	if err != nil {
		t.Fatalf("ConfigFromEnv: %v", err)
	}
	if config.MaxOpenConns != 10 || config.MaxIdleConns != 5 || config.ConnMaxLifetime != time.Hour {
		t.Fatalf("config defaults = %+v", config)
	}
}

func TestEmbeddedMigrationsAreOrderedAndChecksummed(t *testing.T) {
	migrations, err := EmbeddedMigrations()
	if err != nil {
		t.Fatalf("EmbeddedMigrations: %v", err)
	}
	if len(migrations) != 3 || migrations[0].Version != 1 || migrations[1].Version != 2 || migrations[2].Version != 3 {
		t.Fatalf("migrations = %+v", migrations)
	}
	if migrations[0].Checksum == "" || migrations[1].Checksum == "" || migrations[0].Checksum == migrations[1].Checksum {
		t.Fatalf("invalid migration checksums = %+v", migrations)
	}
}

func TestRunMigrationsRejectsNilDatabase(t *testing.T) {
	if err := RunMigrations(context.Background(), nil); err == nil {
		t.Fatal("RunMigrations accepted a nil database")
	}
}
