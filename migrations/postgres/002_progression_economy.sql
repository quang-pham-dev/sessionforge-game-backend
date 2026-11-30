CREATE TABLE IF NOT EXISTS player_progression (
    player_id UUID PRIMARY KEY REFERENCES player_identities(player_id),
    xp BIGINT NOT NULL DEFAULT 0 CHECK (xp >= 0),
    level INTEGER NOT NULL DEFAULT 1 CHECK (level >= 1),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS player_wallets (
    player_id UUID PRIMARY KEY REFERENCES player_identities(player_id),
    reward_points BIGINT NOT NULL DEFAULT 0 CHECK (reward_points >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS processed_game_events (
    event_id TEXT PRIMARY KEY,
    event_type TEXT NOT NULL,
    player_id UUID NOT NULL REFERENCES player_identities(player_id),
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
