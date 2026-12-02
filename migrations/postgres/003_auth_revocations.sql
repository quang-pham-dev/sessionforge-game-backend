CREATE TABLE IF NOT EXISTS token_revocations (
    token_id TEXT PRIMARY KEY,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS token_revocations_expires_at_idx ON token_revocations (expires_at);
