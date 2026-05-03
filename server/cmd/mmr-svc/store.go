package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/PLACEHOLDER-OWNER/prophunt/server/internal/glicko"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgStore struct {
	pool *pgxpool.Pool
}

// GetRatings returns Glicko-2 state for the requested user IDs, defaulting
// to glicko.DefaultRating() for users with no profile row yet.
func (s *pgStore) GetRatings(ctx context.Context, userIDs []string) (map[string]glicko.Rating, error) {
	out := make(map[string]glicko.Rating, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, mmr_rating, mmr_deviation, mmr_volatility
		FROM profiles
		WHERE id::text = ANY($1)
	`, userIDs)
	if err != nil {
		return nil, fmt.Errorf("query ratings: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		var rating, deviation int
		var vol float64
		if err := rows.Scan(&id, &rating, &deviation, &vol); err != nil {
			return nil, fmt.Errorf("scan rating: %w", err)
		}
		out[id] = glicko.Rating{
			R:     float64(rating),
			RD:    float64(deviation),
			Sigma: vol,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Default for any IDs not found.
	for _, id := range userIDs {
		if _, ok := out[id]; !ok {
			out[id] = glicko.DefaultRating()
		}
	}
	return out, nil
}

// WriteRatings upserts the supplied ratings inside one transaction so a
// partial write can't leave the leaderboard inconsistent.
func (s *pgStore) WriteRatings(ctx context.Context, ratings map[string]glicko.Rating) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	for id, r := range ratings {
		_, err := tx.Exec(ctx, `
			INSERT INTO profiles (id, mmr_rating, mmr_deviation, mmr_volatility)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO UPDATE SET
				mmr_rating     = EXCLUDED.mmr_rating,
				mmr_deviation  = EXCLUDED.mmr_deviation,
				mmr_volatility = EXCLUDED.mmr_volatility
		`, id, int(r.R+0.5), int(r.RD+0.5), r.Sigma)
		if err != nil {
			return fmt.Errorf("upsert rating for %s: %w", id, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// ListAllRatings returns user_id → mmr_rating for every profile, used to
// seed the Redis leaderboard at startup.
func (s *pgStore) ListAllRatings(ctx context.Context) (map[string]int, error) {
	rows, err := s.pool.Query(ctx, `SELECT id::text, mmr_rating FROM profiles`)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return map[string]int{}, nil
		}
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var id string
		var mmr int
		if err := rows.Scan(&id, &mmr); err != nil {
			return nil, err
		}
		out[id] = mmr
	}
	return out, rows.Err()
}
