package main

import (
	"context"
	"log/slog"
	"sort"
	"sync"
	"time"
)

type ticket struct {
	UserID   string    `json:"user_id"`
	MMR      int       `json:"mmr"`
	JoinedAt time.Time `json:"joined_at"`
}

// queue is the in-process ticket pool the in-memory matchmaker draws from.
// Phase 6 lives here; Phase 7 (per MIGRATION.md) replaces it with calls to
// Open Match's Frontend gRPC.
type queue struct {
	mu             sync.Mutex
	tickets        map[string]*ticket // userID -> ticket
	createdMatches []match
}

type match struct {
	MatchID   string    `json:"match_id"`
	CreatedAt time.Time `json:"created_at"`
	UserIDs   []string  `json:"user_ids"`
	AvgMMR    int       `json:"avg_mmr"`
	MMRSpread int       `json:"mmr_spread"`
}

type queueSnapshot struct {
	Tickets        []*ticket `json:"tickets"`
	CreatedMatches []match   `json:"created_matches"`
}

func newQueue() *queue {
	return &queue{tickets: map[string]*ticket{}}
}

// upsert returns true if this is a new ticket; false if the user was
// already queued and we just refreshed their MMR.
func (q *queue) upsert(userID string, mmr int) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	existing, ok := q.tickets[userID]
	if ok {
		existing.MMR = mmr
		return false
	}
	q.tickets[userID] = &ticket{
		UserID:   userID,
		MMR:      mmr,
		JoinedAt: time.Now().UTC(),
	}
	return true
}

func (q *queue) snapshot() queueSnapshot {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := queueSnapshot{
		Tickets:        make([]*ticket, 0, len(q.tickets)),
		CreatedMatches: append([]match(nil), q.createdMatches...),
	}
	for _, t := range q.tickets {
		copy := *t
		out.Tickets = append(out.Tickets, &copy)
	}
	sort.Slice(out.Tickets, func(i, j int) bool { return out.Tickets[i].MMR < out.Tickets[j].MMR })
	return out
}

// drain pulls every ticket out for matching this tick, returning them
// sorted ascending by MMR. The matcher will requeue any that didn't fit
// into a match.
func (q *queue) drain() []*ticket {
	q.mu.Lock()
	defer q.mu.Unlock()
	tickets := make([]*ticket, 0, len(q.tickets))
	for _, t := range q.tickets {
		tickets = append(tickets, t)
	}
	q.tickets = map[string]*ticket{}
	sort.Slice(tickets, func(i, j int) bool { return tickets[i].MMR < tickets[j].MMR })
	return tickets
}

func (q *queue) requeue(tickets []*ticket) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, t := range tickets {
		if _, exists := q.tickets[t.UserID]; !exists {
			q.tickets[t.UserID] = t
		}
	}
}

func (q *queue) recordMatch(m match) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.createdMatches = append(q.createdMatches, m)
	// Cap the in-memory log so a long-running dev stack doesn't grow without
	// bound. Last 50 matches is plenty for /v1/queue/status inspection.
	if len(q.createdMatches) > 50 {
		q.createdMatches = q.createdMatches[len(q.createdMatches)-50:]
	}
}

// matcher runs the periodic match-finding loop.
type matcher struct {
	queue     *queue
	matchSize int
	mmrWindow int
	logger    *slog.Logger
}

func (m *matcher) run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			m.tick()
		}
	}
}

func (m *matcher) tick() {
	tickets := m.queue.drain()
	if len(tickets) < m.matchSize {
		m.queue.requeue(tickets)
		return
	}

	// Greedy: walk the MMR-sorted list; for each starting position, take up
	// to matchSize consecutive tickets that all fit within mmrWindow of the
	// lowest-rated ticket in the prospective group.
	matched := map[int]bool{}
	for i := 0; i+m.matchSize <= len(tickets); i++ {
		if matched[i] {
			continue
		}
		// Skip starting points already absorbed into an earlier match.
		// (We never set matched[i] for i in (start..end) below, so this is
		// just defense in depth.)
		group := []int{i}
		for j := i + 1; j < len(tickets) && len(group) < m.matchSize; j++ {
			if matched[j] {
				continue
			}
			if tickets[j].MMR-tickets[i].MMR <= m.mmrWindow {
				group = append(group, j)
			} else {
				break
			}
		}
		if len(group) < m.matchSize {
			continue
		}
		ids := make([]string, len(group))
		var sum, lo, hi int
		lo = tickets[group[0]].MMR
		hi = lo
		for k, idx := range group {
			ids[k] = tickets[idx].UserID
			sum += tickets[idx].MMR
			if tickets[idx].MMR < lo {
				lo = tickets[idx].MMR
			}
			if tickets[idx].MMR > hi {
				hi = tickets[idx].MMR
			}
			matched[idx] = true
		}
		mt := match{
			MatchID:   "stub-" + time.Now().UTC().Format("20060102T150405.000"),
			CreatedAt: time.Now().UTC(),
			UserIDs:   ids,
			AvgMMR:    sum / len(group),
			MMRSpread: hi - lo,
		}
		m.queue.recordMatch(mt)
		m.logger.Info("would create match",
			"match_id", mt.MatchID,
			"user_ids", mt.UserIDs,
			"avg_mmr", mt.AvgMMR,
			"mmr_spread", mt.MMRSpread,
		)
	}

	// Anything not matched goes back on the queue for the next tick.
	leftover := make([]*ticket, 0, len(tickets))
	for i, t := range tickets {
		if !matched[i] {
			leftover = append(leftover, t)
		}
	}
	m.queue.requeue(leftover)
}
