CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Events table — partitioned by ts (RANGE) so daily partitions can be
-- dropped or archived without touching the rest of the data. Day
-- partitions themselves are created at runtime by partitions.go for
-- yesterday + 30 days ahead, with a daily maintenance loop that adds
-- new ones as time advances.
--
-- Partition key (ts) must be part of any unique constraint, hence the
-- composite (id, ts) primary key.
CREATE TABLE IF NOT EXISTS events (
    id          UUID NOT NULL DEFAULT gen_random_uuid(),
    ts          TIMESTAMPTZ NOT NULL DEFAULT now(),
    kind        TEXT NOT NULL,
    player_id   TEXT,
    match_id    TEXT,
    payload     JSONB NOT NULL DEFAULT '{}'::jsonb,
    PRIMARY KEY (id, ts)
) PARTITION BY RANGE (ts);

-- Indexes on the partitioned parent are inherited by every partition.
CREATE INDEX IF NOT EXISTS events_ts_idx ON events (ts DESC);
CREATE INDEX IF NOT EXISTS events_kind_ts_idx ON events (kind, ts DESC);
CREATE INDEX IF NOT EXISTS events_player_ts_idx ON events (player_id, ts DESC) WHERE player_id IS NOT NULL;
