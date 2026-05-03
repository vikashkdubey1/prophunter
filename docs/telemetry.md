# Telemetry pipeline

## Today (Phase 10)

Game servers POST batches of events to `telemetry-svc`:

```
POST  /v1/events          — gated by X-Ingest-Token (TELEMETRY_INGEST_KEY)
GET   /v1/events/recent   — JWT-gated, requires Role=admin claim
```

Events land in a single `events` table partitioned by day:

```
events
├── events_20260502
├── events_20260503    (today)
├── events_20260504
└── events_20260605    (today + 30, pre-created at boot)
```

`telemetry-svc/main.go` calls `ensurePartitions` at startup for
yesterday + 30 days ahead, plus a background goroutine that re-ensures
the window once every 24 h. So partition coverage rolls forward without
operator intervention.

Indexes on the parent (inherited by every partition):
- `events_ts_idx` — `ts DESC`
- `events_kind_ts_idx` — `(kind, ts DESC)`
- `events_player_ts_idx` — `(player_id, ts DESC)` (partial, where
  `player_id IS NOT NULL`)

## Future — BigQuery export

Long-term storage and ad-hoc analytics shouldn't live in the same
Postgres that serves live writes. The plan is to dump finalised daily
partitions to GCS, then `bq load` them into a BigQuery dataset for SQL
analytics + dashboards.

**Not implemented** — this section is the design doc, not code.

### Sketched cron

A daily Kubernetes `CronJob` (probably alongside `mmr-svc` in the same
namespace) does the following for the partition that closed yesterday:

1. **Snapshot the partition** to a parquet file:
   ```sql
   COPY (SELECT * FROM events_20260503)
   TO PROGRAM 'pg_dump-to-parquet --output /tmp/events_20260503.parquet'
   ```
   Or simpler: `pg_dump --table=events_20260503 --data-only --column-inserts`
   piped to a converter, then upload.
2. **Upload to GCS**:
   ```bash
   gsutil cp /tmp/events_20260503.parquet \
     gs://prophunt-telemetry-archive/raw/dt=2026-05-03/events.parquet
   ```
3. **Load into BigQuery** (partition-aware table, partition column = `ts`):
   ```bash
   bq load --source_format=PARQUET \
     --time_partitioning_field=ts \
     prophunt:telemetry.events \
     gs://prophunt-telemetry-archive/raw/dt=2026-05-03/events.parquet
   ```
4. **Detach + drop the Postgres partition** once the BigQuery load
   succeeds:
   ```sql
   ALTER TABLE events DETACH PARTITION events_20260503;
   DROP TABLE events_20260503;
   ```

### What needs to exist before this can be wired

- A GCS bucket `prophunt-telemetry-archive` with a sane lifecycle
  policy (e.g. Standard → Nearline at 30 days, Coldline at 365).
- A BigQuery dataset `prophunt.telemetry` with the `events` table
  partitioned by `ts`.
- A service account with:
  - Postgres `SELECT` on `events` partitions (read-only role).
  - GCS `objects.create` on the bucket.
  - BigQuery `Job User` + `Data Editor` on the dataset.
- Workload Identity (or a base64'd service-account key in a Secret) so
  the CronJob can authenticate without baking creds into the image.

### Why this isn't done in Phase 10

- The dual-write window during the initial rollout needs care (don't
  drop a Postgres partition before BigQuery is verified).
- Schema evolution: adding a column to `events.payload` is free in
  Postgres (jsonb) but BigQuery wants explicit columns for the analyst
  fields. The first time a payload key matters for analysis is the
  first time we extend the BigQuery schema — push that decision until
  it actually matters.
- Costs aren't high yet. A few hundred MB/day of anti-cheat events
  fits comfortably in Postgres for months.

Pick this up in Phase 11+ once we have real volume to plan against.
