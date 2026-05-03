package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgStore struct {
	pool *pgxpool.Pool
}

func (s *pgStore) InsertBatch(ctx context.Context, events []eventIn) error {
	if len(events) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, e := range events {
		ts := time.Now().UTC()
		if e.Ts != nil {
			ts = e.Ts.UTC()
		}
		payload := []byte(e.Payload)
		if len(payload) == 0 {
			payload = []byte("{}")
		}
		batch.Queue(
			`INSERT INTO events (ts, kind, player_id, match_id, payload) VALUES ($1, $2, $3, $4, $5)`,
			ts, e.Kind, e.PlayerID, e.MatchID, payload,
		)
	}
	res := s.pool.SendBatch(ctx, batch)
	// Discarding Close()'s error is intentional: per-statement query
	// errors (constraint violations, syntax, etc.) are surfaced via the
	// Exec() loop below. Close() only reports cleanup-stream state
	// (connection condition, discarded-unread-results on early return) —
	// nothing not already returned to the caller above.
	defer func() { _ = res.Close() }()
	for i := range events {
		if _, err := res.Exec(); err != nil {
			return fmt.Errorf("insert event %d: %w", i, err)
		}
	}
	return nil
}

func (s *pgStore) Recent(ctx context.Context, limit int) ([]eventOut, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, ts, kind, player_id, match_id, payload
		 FROM events
		 ORDER BY ts DESC
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]eventOut, 0, limit)
	for rows.Next() {
		var e eventOut
		if err := rows.Scan(&e.ID, &e.Ts, &e.Kind, &e.PlayerID, &e.MatchID, &e.Payload); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
