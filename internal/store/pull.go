package store

import (
	"errors"

	"github.com/jackc/pgx/v5"
)

// Pull-cursor persistence for outbound integrations (vpspoll). The cursor is
// the last ingested remote event ID; storing it in Postgres means a restart or
// redeploy resumes exactly where the previous process stopped.

// GetPullCursor returns the last ingested event ID for the named pull source
// (0 when nothing has been ingested yet).
func (s *Store) GetPullCursor(c ctx, name string) (int64, error) {
	var cur int64
	err := s.db.QueryRow(c, `SELECT cursor FROM pull_cursors WHERE name=$1`, name).Scan(&cur)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return cur, err
}

// SetPullCursor advances the named source's high-watermark.
func (s *Store) SetPullCursor(c ctx, name string, cursor int64) error {
	_, err := s.db.Exec(c,
		`INSERT INTO pull_cursors (name, cursor) VALUES ($1,$2)
		 ON CONFLICT (name) DO UPDATE SET cursor=EXCLUDED.cursor`,
		name, cursor)
	return err
}
