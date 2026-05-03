package main

import (
	"context"

	"github.com/redis/go-redis/v9"
)

const leaderboardKey = "leaderboard:mmr"

// Ranker resolves a user's rank percentile (0-100; 100 = best) from
// whichever leaderboard backend is wired in. Implementations return
// (nil, nil) when the user isn't on the board yet — that's not an error,
// just "no percentile available."
type Ranker interface {
	Percentile(ctx context.Context, userID string) (*float64, error)
}

type redisRanker struct {
	rdb *redis.Client
}

func (r *redisRanker) Percentile(ctx context.Context, userID string) (*float64, error) {
	rank, err := r.rdb.ZRevRank(ctx, leaderboardKey, userID).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	total, err := r.rdb.ZCard(ctx, leaderboardKey).Result()
	if err != nil {
		return nil, err
	}
	if total <= 0 {
		return nil, nil
	}
	// rank is 0-indexed (0 = best); percentile = (N - rank) / N * 100,
	// so the top player gets ~100, the worst ~ (1/N)*100.
	pct := float64(total-rank) / float64(total) * 100.0
	return &pct, nil
}
