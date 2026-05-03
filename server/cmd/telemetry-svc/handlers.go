package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type Store interface {
	InsertBatch(ctx context.Context, events []eventIn) error
	Recent(ctx context.Context, limit int) ([]eventOut, error)
}

type eventIn struct {
	Kind     string          `json:"kind"`
	Ts       *time.Time      `json:"ts,omitempty"`
	PlayerID *string         `json:"player_id,omitempty"`
	MatchID  *string         `json:"match_id,omitempty"`
	Payload  json.RawMessage `json:"payload,omitempty"`
}

type eventOut struct {
	ID       string          `json:"id"`
	Ts       time.Time       `json:"ts"`
	Kind     string          `json:"kind"`
	PlayerID *string         `json:"player_id,omitempty"`
	MatchID  *string         `json:"match_id,omitempty"`
	Payload  json.RawMessage `json:"payload"`
}

type ingestRequest struct {
	Events []eventIn `json:"events"`
}

type handlers struct {
	store  Store
	logger *slog.Logger
}

func (h *handlers) ingest(w http.ResponseWriter, r *http.Request) {
	var req ingestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	// Reasonable bounds: empty batches are wasteful, very large batches
	// risk single-tx blocking. Game servers should send batches every
	// few seconds, comfortably under 10k.
	if len(req.Events) == 0 {
		writeError(w, http.StatusBadRequest, "empty_batch")
		return
	}
	if len(req.Events) > 10000 {
		writeError(w, http.StatusBadRequest, "batch_too_large")
		return
	}
	for i, e := range req.Events {
		if e.Kind == "" {
			writeError(w, http.StatusBadRequest, "missing_kind")
			h.logger.Warn("missing kind in event", "index", i)
			return
		}
	}
	if err := h.store.InsertBatch(r.Context(), req.Events); err != nil {
		h.logger.Error("insert batch", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "insert_failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"ingested": len(req.Events)})
}

func (h *handlers) recent(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if s := r.URL.Query().Get("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 && n <= 1000 {
			limit = n
		}
	}
	events, err := h.store.Recent(r.Context(), limit)
	if err != nil {
		h.logger.Error("recent lookup", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "lookup_failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events, "count": len(events)})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
