package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/PLACEHOLDER-OWNER/prophunt/server/internal/glicko"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const leaderboardKey = "leaderboard:mmr"

// Store is the persistence boundary for mmr-svc.
type Store interface {
	GetRatings(ctx context.Context, userIDs []string) (map[string]glicko.Rating, error)
	WriteRatings(ctx context.Context, ratings map[string]glicko.Rating) error
	ListAllRatings(ctx context.Context) (map[string]int, error)
}

type matchResult struct {
	PlayerID string  `json:"player_id"`
	Score    float64 `json:"score"`
}

type matchResultRequest struct {
	MatchID string        `json:"match_id"`
	Results []matchResult `json:"results"`
}

type leaderboardRow struct {
	UserID string  `json:"user_id"`
	MMR    float64 `json:"mmr"`
	Rank   int     `json:"rank"`
}

type handlers struct {
	store         Store
	rdb           *redis.Client
	internalToken string
	logger        *slog.Logger
}

func (h *handlers) submitResult(w http.ResponseWriter, r *http.Request) {
	var req matchResultRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	if req.MatchID == "" || len(req.Results) < 2 {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	// Pull current ratings for everyone in the match.
	ids := make([]string, len(req.Results))
	for i, r := range req.Results {
		ids[i] = r.PlayerID
	}
	current, err := h.store.GetRatings(r.Context(), ids)
	if err != nil {
		h.logger.Error("get ratings", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "lookup_failed")
		return
	}

	// Compute new ratings. For player P with score sP, opponents are every
	// other player and the per-pair score is derived from sP vs sO. This is
	// a Phase-6 simplification — within-team comparisons collapse to 0.5
	// (mathematically neutral); a future iteration can carry team info.
	updated := make(map[string]glicko.Rating, len(req.Results))
	for i, p := range req.Results {
		opponents := make([]glicko.Rating, 0, len(req.Results)-1)
		scores := make([]float64, 0, len(req.Results)-1)
		for j, o := range req.Results {
			if i == j {
				continue
			}
			opp, ok := current[o.PlayerID]
			if !ok {
				opp = glicko.DefaultRating()
			}
			opponents = append(opponents, opp)
			scores = append(scores, pairScore(p.Score, o.Score))
		}
		me, ok := current[p.PlayerID]
		if !ok {
			me = glicko.DefaultRating()
		}
		updated[p.PlayerID] = glicko.Update(me, opponents, scores)
	}

	if err := h.store.WriteRatings(r.Context(), updated); err != nil {
		h.logger.Error("write ratings", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "write_failed")
		return
	}

	// Push new ratings into the leaderboard ZSET. Best-effort: if Redis is
	// transiently down the postgres write is still authoritative and the
	// next rebuild will catch up.
	zArgs := make([]redis.Z, 0, len(updated))
	for id, rating := range updated {
		zArgs = append(zArgs, redis.Z{Score: rating.R, Member: id})
	}
	if err := h.rdb.ZAdd(r.Context(), leaderboardKey, zArgs...).Err(); err != nil {
		h.logger.Warn("zadd leaderboard", "error", err.Error())
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"match_id": req.MatchID,
		"updated":  len(updated),
	})
}

func (h *handlers) leaderboard(w http.ResponseWriter, r *http.Request) {
	limit := int64(100)
	if s := r.URL.Query().Get("limit"); s != "" {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 0 && n <= 1000 {
			limit = n
		}
	}
	zs, err := h.rdb.ZRevRangeWithScores(r.Context(), leaderboardKey, 0, limit-1).Result()
	if err != nil {
		h.logger.Error("zrevrange", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "leaderboard_failed")
		return
	}
	rows := make([]leaderboardRow, len(zs))
	for i, z := range zs {
		userID, _ := z.Member.(string)
		rows[i] = leaderboardRow{UserID: userID, MMR: z.Score, Rank: i + 1}
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": rows})
}

// pairScore translates two players' overall match scores into the relative
// score one of them earned against the other:
//
//	sP > sO  -> 1   (P beat O)
//	sP < sO  -> 0   (P lost to O)
//	sP == sO -> 0.5 (drew, including same-team neutralisation)
func pairScore(sP, sO float64) float64 {
	switch {
	case sP > sO:
		return 1
	case sP < sO:
		return 0
	default:
		return 0.5
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

// rebuildLeaderboardIfMissing populates the Redis ZSET from the profiles
// table when the ZSET is empty — typically on a fresh stack or after a
// Redis flush. Idempotent: a no-op when the ZSET already has members.
func rebuildLeaderboardIfMissing(ctx context.Context, logger *slog.Logger, pool *pgxpool.Pool, rdb *redis.Client) error {
	count, err := rdb.ZCard(ctx, leaderboardKey).Result()
	if err != nil {
		return fmt.Errorf("zcard: %w", err)
	}
	if count > 0 {
		logger.Info("leaderboard already populated", "count", count)
		return nil
	}
	store := &pgStore{pool: pool}
	all, err := store.ListAllRatings(ctx)
	if err != nil {
		return fmt.Errorf("list ratings: %w", err)
	}
	if len(all) == 0 {
		logger.Info("no profiles to seed leaderboard")
		return nil
	}
	zArgs := make([]redis.Z, 0, len(all))
	for id, mmr := range all {
		zArgs = append(zArgs, redis.Z{Score: float64(mmr), Member: id})
	}
	if err := rdb.ZAdd(ctx, leaderboardKey, zArgs...).Err(); err != nil {
		return fmt.Errorf("zadd seed: %w", err)
	}
	logger.Info("rebuilt leaderboard", "count", len(all))
	return nil
}
