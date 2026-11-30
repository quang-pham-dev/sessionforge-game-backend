package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	postgresmigrations "sessionforge/migrations/postgres"
)

type Migration struct {
	Version  int
	Name     string
	SQL      string
	Checksum string
}

func EmbeddedMigrations() ([]Migration, error) {
	entries, err := fs.Glob(postgresmigrations.Files, "*.sql")
	if err != nil {
		return nil, err
	}
	sort.Strings(entries)
	migrations := make([]Migration, 0, len(entries))
	seen := map[int]struct{}{}
	for _, name := range entries {
		version, err := migrationVersion(name)
		if err != nil {
			return nil, err
		}
		if _, exists := seen[version]; exists {
			return nil, fmt.Errorf("duplicate migration version: %d", version)
		}
		seen[version] = struct{}{}
		contents, err := fs.ReadFile(postgresmigrations.Files, name)
		if err != nil {
			return nil, err
		}
		hash := sha256.Sum256(contents)
		migrations = append(migrations, Migration{Version: version, Name: name, SQL: string(contents), Checksum: hex.EncodeToString(hash[:])})
	}
	return migrations, nil
}

func RunMigrations(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return errors.New("database is required")
	}
	if _, err := db.ExecContext(ctx, `SELECT pg_advisory_lock(72561001)`); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}
	defer db.ExecContext(ctx, `SELECT pg_advisory_unlock(72561001)`) // best effort unlock
	if _, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS sessionforge_schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			checksum TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`); err != nil {
		return fmt.Errorf("create migration table: %w", err)
	}
	migrations, err := EmbeddedMigrations()
	if err != nil {
		return err
	}
	for _, migration := range migrations {
		var checksum string
		err := db.QueryRowContext(ctx, `SELECT checksum FROM sessionforge_schema_migrations WHERE version = $1`, migration.Version).Scan(&checksum)
		if err == nil {
			if checksum != migration.Checksum {
				return fmt.Errorf("migration checksum changed: %s", migration.Name)
			}
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("check migration %s: %w", migration.Name, err)
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %s: %w", migration.Name, err)
		}
		if _, err := tx.ExecContext(ctx, migration.SQL); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply migration %s: %w", migration.Name, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO sessionforge_schema_migrations (version, name, checksum) VALUES ($1, $2, $3)`, migration.Version, migration.Name, migration.Checksum); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %s: %w", migration.Name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", migration.Name, err)
		}
	}
	return nil
}

func migrationVersion(name string) (int, error) {
	base := filepath.Base(name)
	parts := strings.SplitN(base, "_", 2)
	if len(parts) != 2 {
		return 0, fmt.Errorf("migration name must start with a numeric version: %s", name)
	}
	version, err := strconv.Atoi(parts[0])
	if err != nil || version < 1 {
		return 0, fmt.Errorf("invalid migration version: %s", name)
	}
	return version, nil
}
