package postgres

import "embed"

// Files contains the canonical PostgreSQL migrations shipped with SessionForge.
//
//go:embed *.sql
var Files embed.FS
