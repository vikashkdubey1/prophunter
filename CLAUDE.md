# Prop Hunt Multiplayer — Project Context

This file is read automatically by Claude Code at the start of every session. It defines what this project is, the rules you must follow, and the conventions used throughout the codebase. Re-read it whenever a session feels off-track.

---

## What we're building

A cross-platform multiplayer Prop Hunt game.

- **Targets:** Windows, macOS, Linux, iPadOS, Android tablets.
- **Match size:** 12 players (4 hunters / 8 props), configurable.
- **Scale goal:** matchmaking, ranked play, dedicated servers, ~50k peak CCU.
- **Engine:** Unity 2022.3 LTS with URP.
- **Networking:** Fish-Networking (FishNet), server-authoritative with client prediction.
- **Backend:** Go microservices, PostgreSQL, Redis, Open Match for matchmaking, Agones on Kubernetes for game-server orchestration.

---

## Repository layout

This is a **monorepo** with two top-level workspaces:

```
/                       repo root
├── CLAUDE.md           this file
├── README.md           human-facing setup/run instructions
├── client/             Unity project (gitignored Library/, Temp/, etc.)
│   └── Assets/_Project/
│       ├── Art/
│       ├── Audio/
│       ├── Code/
│       │   ├── Gameplay/
│       │   │   ├── Movement/
│       │   │   ├── PropTransform/
│       │   │   ├── Combat/
│       │   │   └── MatchFlow/
│       │   ├── Networking/
│       │   │   ├── Prediction/
│       │   │   ├── LagComp/
│       │   │   └── AntiCheat/
│       │   ├── UI/
│       │   │   ├── HUD/
│       │   │   ├── Menus/
│       │   │   └── TouchControls/
│       │   ├── Platform/
│       │   │   ├── Input/
│       │   │   ├── Backend/
│       │   │   └── Analytics/
│       │   └── Bootstrap/
│       ├── Prefabs/
│       ├── Scenes/
│       └── Settings/
├── server/             Go monorepo for backend services
│   ├── cmd/
│   │   ├── auth-svc/
│   │   ├── profile-svc/
│   │   ├── mmr-svc/
│   │   ├── match-svc/
│   │   ├── party-svc/
│   │   └── matchmaker/
│   ├── internal/
│   │   ├── db/
│   │   ├── glicko/
│   │   └── openmatch/
│   ├── go.mod
│   └── Makefile
├── deploy/
│   ├── helm/
│   ├── agones/
│   └── k8s/
├── gameserver/         Dockerfile + scripts for the Unity headless server image
└── .github/workflows/  CI for client and server builds
```

When you create new files, put them in the right place. If you're unsure, ask before creating.

---

## Conventions

### C# (Unity client)

- **Namespaces:** `PropHunt.Gameplay.Movement`, `PropHunt.Networking.Prediction`, etc. — mirror the folder structure.
- **Style:** PascalCase types and public members, `_camelCase` private fields, `camelCase` locals/parameters. No `m_` prefix.
- **Async:** prefer `UniTask` over `Task` for game-loop-friendly async; if you add it, use the package `com.cysharp.unitask`. Don't add it speculatively — wait until it's needed.
- **Networking:** every networked behaviour inherits from `FishNet.Object.NetworkBehaviour`. Server-authoritative by default. Anything client-predicted **must** also have a server-side reconcile.
- **FishNet version:** pinned to **4.7.2** (or compatible 4.x). Prediction code uses **Prediction V2** — override `CreateReconcile()` and call your `[Reconcile]` method from inside it; do NOT use the V1 pattern of hooking `TimeManager.OnPostTick` to send reconciles, that API was removed in v4. See `client/.../Gameplay/Movement/PropHuntMovement.cs` and the package's `Demos/Prediction/Rigidbody/RigidbodyPrediction.cs` for the canonical shape.
- **No `Update()` for networked logic** — use `TimeManager.OnTick` so behaviour is deterministic across clients.
- **Allocations:** avoid per-frame allocations in gameplay code. No LINQ in `Update`, `OnTick`, or hot paths.

### Go (server)

- **Module path:** `github.com/<owner>/prophunt/server` (replace `<owner>` once known; ask the user).
- **One service per `cmd/` subdir,** each with its own `main.go`.
- **Shared packages live in `internal/`** so they can't be imported externally.
- **Errors:** wrap with `fmt.Errorf("context: %w", err)`. Never swallow.
- **Logging:** `log/slog`, JSON handler, leveled.
- **HTTP:** chi router. Health endpoint `/healthz` on every service.
- **Config:** environment variables only, parsed via `envconfig` or similar at startup. No config files in the repo.
- **Tests:** every public function in `internal/` has a `_test.go`. Run via `go test ./...`.

### Git

- **Trunk-based.** Branches: `feat/<short-name>`, `fix/<short-name>`, `chore/<short-name>`.
- **Commit messages:** Conventional Commits — `feat:`, `fix:`, `chore:`, `docs:`, `refactor:`, `test:`.
- **One logical change per commit.** No "WIP" commits on main.
- **`.gitignore`** must cover Unity's `Library/`, `Temp/`, `Logs/`, `Build/`, `Builds/`, `obj/`, `*.csproj`, `*.sln`, plus Go's `bin/` and any `.env` files.

---

## Architectural rules — do not violate

1. **The server is the source of truth.** Clients predict for feel; the server simulates and reconciles. If a piece of logic affects gameplay outcomes (damage, scoring, prop validity, win conditions), it runs on the server.
2. **Clients never trust input from other clients.** All RPCs from clients are validated server-side: range checks, cooldown checks, role checks, line-of-sight.
3. **No localStorage-style hidden state.** Every meaningful piece of state is either networked or explicitly client-only and labeled as such.
4. **Tick-driven, not frame-driven.** Gameplay logic runs on `OnTick` at 30Hz server / 60Hz client interpolation.
5. **No hardcoded asset references in gameplay code.** Use Addressables or ScriptableObject registries (e.g., `PropRegistry`).
6. **Backend services are stateless.** State lives in Postgres or Redis. A service crashing and restarting must be a non-event.
7. **No secrets in the repo.** API keys, JWT signing keys, DB passwords come from environment variables or a secrets manager.

---

## When in doubt

- **Prefer asking over guessing.** If a task is ambiguous (which map? which player count? which platform first?), ask before writing code.
- **Prefer small, verifiable steps.** Don't generate 1,000 lines across 20 files in one go. Build the smallest thing that compiles and runs, then iterate.
- **Always run the verification step at the end of a phase** (e.g., `go build ./...`, Unity batch-mode compile check, or whatever the phase prompt specifies). Don't claim done without verification.
- **Update this file** if you make a structural decision the next session needs to know about. Keep it concise.

---

## Current status

_(Update this section at the end of each phase.)_

- [x] Phase 0 — Repo bootstrap
- [x] Phase 1 — Unity project + FishNet
- [x] Phase 2 — Movement with prediction
- [x] Phase 3 — Prop transform + combat
- [x] Phase 4 — Match flow & round state
- [x] Phase 5 — Backend skeleton (auth, profile)
- [x] Phase 6 — Matchmaking & MMR
- [x] Phase 7 — Dedicated server build & Agones
- [x] Phase 8 — Touch controls & tablet builds
- [x] Phase 9 — CI/CD
- [x] Phase 10 — Anti-cheat & telemetry

---

## Known TODOs

Things deliberately deferred — pick these up post-Phase-10 once the
foundation is in production and signal informs prioritisation.

- **Lag-comp rewinding for `LineOfSightValidator`** — Phase 10 ships a
  non-rewound raycast. Real fairness needs the server to rewind every
  networked player position to the client's reported tick before
  raycasting. Hooks are in place (`clientTick` is already plumbed from
  `HitscanWeapon.CmdFire`); needs a tick-indexed transform history per
  networked actor.
- **BigQuery export** for `telemetry-svc` — `docs/telemetry.md` is the
  design doc; the daily CronJob that snapshots Postgres partitions →
  GCS → BigQuery is not implemented. Wait for real volume to plan
  costs / schema against.
- **Real Open Match migration** — Phase 6 ships an in-process
  matchmaker; `server/cmd/matchmaker/MIGRATION.md` is the recipe for
  swapping in Open Match (Frontend / MMF / Director). Trigger when
  concurrent tickets exceed ~5k or region-aware matching matters.
- **`PLACEHOLDER-OWNER`** — replace in `server/go.mod` and the four
  `deploy/helm/*/values.yaml` `image.repository` defaults once the
  GitHub org/owner is decided. Workflows already use
  `${{ github.repository_owner }}` and resolve automatically.
