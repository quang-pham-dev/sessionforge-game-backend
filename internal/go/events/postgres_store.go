package events

import (
	"context"
	"database/sql"
	"errors"
)

// PostgresResultStore is the production transaction boundary. The caller owns
// driver registration and connection pooling; this package owns SQL semantics.
type PostgresResultStore struct{ db *sql.DB }

func NewPostgresResultStore(db *sql.DB) *PostgresResultStore { return &PostgresResultStore{db: db} }

func (s *PostgresResultStore) Apply(ctx context.Context, event TerminalEvent) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errors.Join(ErrTransactionFailed, err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	rewards, err := event.rewardsForPlayers()
	if err != nil {
		return errors.Join(ErrTransactionFailed, err)
	}
	result, err := tx.ExecContext(ctx, `
		INSERT INTO processed_game_events (event_id, event_type, player_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (event_id) DO NOTHING`, event.EventID, event.EventType, rewards[0].PlayerID)
	if err != nil {
		return errors.Join(ErrTransactionFailed, err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return errors.Join(ErrTransactionFailed, err)
	}
	if rows == 0 {
		if err := tx.Commit(); err != nil {
			return errors.Join(ErrTransactionFailed, err)
		}
		committed = true
		return nil
	}

	for _, reward := range rewards {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO player_progression (player_id, xp, level)
			VALUES ($1, $2, 1)
			ON CONFLICT (player_id) DO UPDATE SET xp = player_progression.xp + EXCLUDED.xp,
			level = FLOOR((player_progression.xp + EXCLUDED.xp) / 100) + 1,
			updated_at = NOW()`, reward.PlayerID, reward.XP)
		if err != nil {
			return errors.Join(ErrTransactionFailed, err)
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO player_wallets (player_id, reward_points)
			VALUES ($1, $2)
			ON CONFLICT (player_id) DO UPDATE SET reward_points = player_wallets.reward_points + EXCLUDED.reward_points,
			updated_at = NOW()`, reward.PlayerID, reward.RewardPoints)
		if err != nil {
			return errors.Join(ErrTransactionFailed, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return errors.Join(ErrTransactionFailed, err)
	}
	committed = true
	return nil
}
