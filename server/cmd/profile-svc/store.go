package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgStore struct {
	pool *pgxpool.Pool
}

// NewPgStore returns a Store backed by the given pgx pool.
func NewPgStore(pool *pgxpool.Pool) Store {
	return &pgStore{pool: pool}
}

func (s *pgStore) GetByUserID(ctx context.Context, userID string) (*Profile, error) {
	var p Profile
	err := s.pool.QueryRow(ctx,
		`SELECT id, username, avatar_url, mmr_rating, created_at
		 FROM profiles WHERE id = $1`,
		userID,
	).Scan(&p.UserID, &p.Username, &p.AvatarURL, &p.MMR, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *pgStore) UpsertOnFirstAccess(ctx context.Context, userID string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO profiles (id) VALUES ($1) ON CONFLICT (id) DO NOTHING`,
		userID,
	)
	return err
}

func (s *pgStore) UpdateProfile(ctx context.Context, userID string, username, avatarURL *string) (*Profile, error) {
	// COALESCE keeps existing column values when the patch sets them to
	// nil, so PATCH can update fields independently.
	var p Profile
	err := s.pool.QueryRow(ctx,
		`UPDATE profiles
		 SET username   = COALESCE($2, username),
		     avatar_url = COALESCE($3, avatar_url)
		 WHERE id = $1
		 RETURNING id, username, avatar_url, mmr_rating, created_at`,
		userID, username, avatarURL,
	).Scan(&p.UserID, &p.Username, &p.AvatarURL, &p.MMR, &p.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			return nil, ErrUsernameTaken
		}
		return nil, err
	}
	return &p, nil
}

func (s *pgStore) IsUsernameTaken(err error) bool {
	return errors.Is(err, ErrUsernameTaken)
}
