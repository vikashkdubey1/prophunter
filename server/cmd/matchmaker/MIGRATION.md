# Matchmaker — Open Match migration path

Phase 6 ships an in-process matchmaker that runs entirely inside this
service: tickets live in a `map[string]*ticket`, a single goroutine matches
them every `TICK_INTERVAL` (5 s), and "would create match" lines are
written to slog instead of allocating game servers.

This document is the recipe for swapping it for [Open Match](https://open-match.dev)
when CCU growth makes the in-process version painful.

## When to migrate

Move when one of these is true:

- **Concurrent tickets in flight regularly exceed ~5,000.** The single-goroutine
  greedy matcher in `queue.go` is O(n²) on each tick; at ~5k tickets each tick
  starts to chew tens of milliseconds.
- **You need region-aware matching.** The current ticket has `MMR + JoinedAt`
  only. Open Match Tickets natively carry arbitrary search fields (region,
  party_id, voice-language) that the MMF can index.
- **Latency-budgeted matching matters.** Open Match's Director can run multiple
  Match-Making Functions (MMFs) concurrently against the same ticket pool and
  pick the best fit per Profile.

If none of the above bite, **don't migrate** — Open Match adds three
infrastructure pieces (Open Match core, MMF, Director) and a gRPC contract
to maintain.

## Mapping our types to Open Match

| Our type                                         | Open Match equivalent           |
| ------------------------------------------------ | ------------------------------- |
| `ticket` (queue.go)                              | `openmatch.Ticket` (proto)      |
| `match` (queue.go)                               | `openmatch.Match` (proto)       |
| `matcher.tick()` (greedy MMR window)             | A custom MMF gRPC server        |
| `handlers.join` (POST /v1/queue/join)            | `Frontend.CreateTicket` call    |
| `handlers.status` (GET /v1/queue/status)         | `Frontend.GetTicket` per ticket |
| logging "would create match" (queue.go matcher)  | Director calling allocator      |

## Concrete migration steps

1. **Stand up Open Match core** in the cluster:
   ```bash
   helm repo add open-match https://open-match.dev/chart/stable
   helm install open-match open-match/open-match \
     --set open-match-core.redis.enabled=true \
     --set open-match-customize.enabled=true \
     --set open-match-customize.evaluator.enabled=true
   ```
   Default ports: Frontend 50504, Backend 50505, Query 50503.

2. **Replace `cmd/matchmaker/handlers.go::join`** to call
   `pb.NewFrontendServiceClient(conn).CreateTicket(ctx, &pb.CreateTicketRequest{
       Ticket: &pb.Ticket{
           Id: <our_user_id>,
           SearchFields: &pb.SearchFields{
               DoubleArgs: map[string]float64{"mmr": float64(mmr)},
           },
       },
   })`.
   `GetTicket` and `DeleteTicket` map similarly. The HTTP surface in
   `handlers.go` stays so the client doesn't see the swap.

3. **Stand up an MMF** as its own deployment (sibling of `matchmaker`).
   Expose `Run(stream RunRequest) returns (stream RunResponse)` per the
   [MMF contract](https://openmatch.dev/site/docs/getting-started/build-a-matchmaker/build-mmf/).
   Port the greedy MMR-window logic from `queue.go::matcher.tick` into the
   `Run` handler — same algorithm, different inputs (a `Pool` of tickets
   delivered by Open Match instead of our in-memory map).

4. **Stand up a Director** (also a sibling deployment) that:
   - Defines a `MatchProfile` for each gamemode/region (Pools of tickets to
     consider together).
   - Loops calling `Backend.FetchMatches` against that Profile, getting back
     proposed matches from the MMF.
   - Calls Agones / your allocator to spin up a `gameserver` (see Phase 7),
     then `Backend.AssignTickets` with the gameserver's connection string.

5. **Delete `queue.go`** in this service and shrink `main.go` to just the
   Frontend wrapper. The Director and MMF own all matching state from then
   on; this service becomes a thin auth + ticket-creation gateway.

## Things you don't need to migrate

- `internal/auth` middleware — keep it; Open Match Frontend doesn't auth
  end users, that's still our job.
- `MMR_WINDOW` / `MATCH_SIZE` envs — translate them into MMF tuning
  constants and `MatchProfile` fields respectively.

## Where to read more

- Open Match concepts overview: <https://openmatch.dev/site/docs/concepts/>
- Frontend / Backend / Query gRPC services:
  <https://openmatch.dev/site/docs/reference/api-reference/>
- Worked example MMF (battle-city sample) in the Open Match repo:
  `examples/functions/golang/soloduel/`
