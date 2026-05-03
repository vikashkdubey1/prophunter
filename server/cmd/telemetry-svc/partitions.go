package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ensurePartitions creates one daily partition per day from yesterday
// (so events with ts in the recent past don't fail to land) through
// (today + daysAhead). Idempotent — uses CREATE TABLE IF NOT EXISTS.
func ensurePartitions(ctx context.Context, pool *pgxpool.Pool, daysAhead int) error {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	for d := -1; d <= daysAhead; d++ {
		day := today.Add(time.Duration(d) * 24 * time.Hour)
		next := day.Add(24 * time.Hour)
		partName := fmt.Sprintf("events_%s", day.Format("20060102"))
		// FOR VALUES FROM (...) TO (...) — Postgres declarative
		// partitioning. Format strings are safe: we control the inputs
		// (a literal date and a fixed table prefix).
		stmt := fmt.Sprintf(
			`CREATE TABLE IF NOT EXISTS %s PARTITION OF events FOR VALUES FROM ('%s') TO ('%s')`,
			partName, day.Format(time.RFC3339), next.Format(time.RFC3339),
		)
		if _, err := pool.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("create partition %s: %w", partName, err)
		}
	}
	return nil
}

// startPartitionMaintenance kicks off a background goroutine that
// re-ensures the partition window once a day. Without it, a long-running
// process would eventually run out of pre-created partitions and start
// rejecting inserts.
func startPartitionMaintenance(ctx context.Context, logger *slog.Logger, pool *pgxpool.Pool, daysAhead int) {
	go func() {
		t := time.NewTicker(24 * time.Hour)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := ensurePartitions(ctx, pool, daysAhead); err != nil {
					logger.Warn("partition maintenance", "error", err.Error())
				}
			}
		}
	}()
}
