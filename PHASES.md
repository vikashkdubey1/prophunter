# Claude Code — Phase Prompts for Prop Hunt

**How to use this file:**

1. Place `CLAUDE.md` (in this same folder) at the root of an empty repo.
2. Run `claude` from the repo root.
3. Paste the phases below **one at a time, in order**. Wait for each phase to complete and verify before pasting the next one.
4. After every phase, ask Claude to update the "Current status" checklist in `CLAUDE.md` and commit.

**Tips that materially improve results:**

- After Claude finishes a phase, run `/compact` if the context is getting long.
- If Claude starts going off-script, type `stop` and re-paste the phase prompt with a clarifying note like "Stick exactly to the file list above. Don't add anything else yet."
- For Unity work, Claude Code can scaffold C# files but **cannot create `.unity` scenes, prefabs, or Unity meta files correctly**. Those steps will say "open Unity and do X manually" — that's expected. Don't try to skip them.
- Use the **Plan Mode** (Shift+Tab in Claude Code) for the bigger phases (5, 6, 7) so you see the file plan before edits happen.

---

## Phase 0 — Repo bootstrap

```
Read CLAUDE.md fully before doing anything else.

Bootstrap this repo:

1. Create a sensible README.md at the root with sections for: project overview (one paragraph), prerequisites (Unity 2022.3 LTS, Go 1.22+, Docker, kubectl), repo layout, how to run client locally, how to run server locally, how to contribute.

2. Create a .gitignore that handles Unity (Library/, Temp/, Logs/, Build/, Builds/, obj/, *.csproj, *.sln, *.userprefs, sysinfo.txt), Go (bin/, vendor/, *.test, *.out), Node (node_modules/), IDE (.vscode/, .idea/, *.swp), OS (.DS_Store, Thumbs.db), and secrets (.env, .env.*).

3. Create the empty directory skeleton listed in CLAUDE.md (just empty dirs with .gitkeep where needed). Do NOT create any source files yet beyond what's listed in this phase.

4. Initialize the Go module at server/ with module path "github.com/PLACEHOLDER-OWNER/prophunt/server". Add a Makefile at server/ with targets: build, test, fmt, lint, run-auth (placeholder).

5. Add a top-level Makefile with targets that delegate: client-build (placeholder echoing "use Unity"), server-build (cd server && make build), server-test, fmt.

6. Verify by running `go mod tidy` in server/ and `go build ./...` (it will succeed because there's no Go code yet — that's fine).

7. Stage and commit as "chore: initial repo scaffold".

Do NOT create Unity files, FishNet, or any service code in this phase. Just structure.
```

**Verify before continuing:** `tree -L 3 -I 'node_modules'` shows the folders, `go build ./...` from `server/` succeeds, `git log` shows one clean commit.

---

## Phase 1 — Unity project + FishNet

⚠️ **This phase has manual Unity steps.** Claude Code cannot create a Unity project from scratch (it needs Unity Hub). Claude will guide you and write the code; you do the GUI clicks.

```
Read CLAUDE.md.

We need to bring up the Unity client. You can't run Unity, so output:

1. A step-by-step manual guide at docs/unity-setup.md covering:
   - Install Unity Hub and Unity 2022.3 LTS (specify a recent patch version — pick one and pin it).
   - Create a new 3D (URP) project at the path `client/` inside this repo.
   - Install FishNet from the Asset Store (free version) OR via OpenUPM — recommend OpenUPM and give the exact command.
   - Set Project Settings → Player → API Compatibility Level to .NET Standard 2.1.
   - Set Project Settings → Editor → Asset Serialization Mode to "Force Text" (required for git).
   - Set Project Settings → Version Control → Mode to "Visible Meta Files".
   - Add a `client/.gitignore` that's Unity-specific (in addition to the root one).

2. Create the namespaces folder structure under `client/Assets/_Project/Code/` matching CLAUDE.md, with one placeholder `.cs` file per namespace folder containing just an empty namespaced class. This guarantees the folders exist in git before Unity is opened. Files needed:

   - Code/Bootstrap/BootstrapMarker.cs
   - Code/Gameplay/Movement/MovementMarker.cs
   - Code/Gameplay/PropTransform/PropTransformMarker.cs
   - Code/Gameplay/Combat/CombatMarker.cs
   - Code/Gameplay/MatchFlow/MatchFlowMarker.cs
   - Code/Networking/Prediction/PredictionMarker.cs
   - Code/Networking/LagComp/LagCompMarker.cs
   - Code/Networking/AntiCheat/AntiCheatMarker.cs
   - Code/UI/HUD/HudMarker.cs
   - Code/UI/Menus/MenusMarker.cs
   - Code/UI/TouchControls/TouchControlsMarker.cs
   - Code/Platform/Input/InputMarker.cs
   - Code/Platform/Backend/BackendMarker.cs
   - Code/Platform/Analytics/AnalyticsMarker.cs

   Each file: `namespace PropHunt.<...> { internal static class <Name>Marker {} }`. Add a comment at the top `// Marker file — keeps folder in git. Delete when real code lands.`

3. Create `client/Assets/_Project/Code/PropHunt.asmdef` so all our code compiles into one assembly named `PropHunt` with references to `FishNet.Runtime` (it'll show as missing until FishNet is installed — that's expected; note this in unity-setup.md).

4. Commit as "feat(client): unity project skeleton + setup docs".

Do NOT write gameplay code yet.
```

**Verify before continuing:** Open Unity Hub manually, follow `docs/unity-setup.md`, confirm the Unity project opens with no compile errors after FishNet installs.

---

## Phase 2 — Movement with prediction

```
Read CLAUDE.md and docs/unity-setup.md so you know FishNet is installed.

Implement client-predicted, server-reconciled movement for a player capsule.

Files to create (in client/Assets/_Project/Code/Gameplay/Movement/):

1. PlayerInput.cs — collects WASD/joystick input each frame, exposes a thread-safe snapshot. Uses Unity's new Input System (assume the package is installed; if it isn't, add a TODO at the top of the file). Define an InputActionAsset reference but don't generate it.

2. MoveData.cs — IReplicateData struct with: Vector2 Move, bool Jump, bool Sprint, plus the tick getter/setter boilerplate.

3. ReconcileData.cs — IReconcileData struct with: Vector3 Position, Quaternion Rotation, Vector3 Velocity, bool Grounded, plus tick boilerplate.

4. PropHuntMovement.cs — NetworkBehaviour subclass implementing the prediction loop exactly as specified in the architecture doc. Move speed and jump force as serialized fields with sensible defaults (5f and 6f). Use Rigidbody. Hook OnTick (input collection + Replicate call) and OnPostTick (server-side Reconcile send).

5. MovementMarker.cs — DELETE this file (the marker is no longer needed).

Code rules:
- No allocations in OnTick/Replicate/Reconcile.
- Replicate must be deterministic given the same MoveData (no Time.deltaTime — use TimeManager.TickDelta).
- The Replicate method handles BOTH client prediction and server simulation; same code path.
- Use Channel.Unreliable for both Replicate and Reconcile.
- Add XML doc comments on each public type explaining its role in the prediction loop.

Also create:
- client/Assets/_Project/Prefabs/Player/.gitkeep with a note in docs/unity-setup.md telling the user to create a Player prefab in Unity (Capsule + Rigidbody + NetworkObject + PropHuntMovement) since you can't make .prefab files.

Verify by running `dotnet build` on the asmdef if possible, otherwise note that verification is "open Unity, confirm no compile errors in the Console".

Commit as "feat(movement): client-predicted, server-reconciled player movement".
```

**Verify before continuing:** Unity console clean. Manually wire a Player prefab and a NetworkManager in a test scene, run as Host + one Client, confirm the client capsule moves smoothly with no rubber-banding.

---

## Phase 3 — Prop transform + combat

```
Read CLAUDE.md.

Implement two systems:

A) Prop transformation (client/Assets/_Project/Code/Gameplay/PropTransform/):

1. PropDefinition.cs — ScriptableObject with: int Id, string DisplayName, Mesh Mesh, Material Material, Vector3 Scale, float HealthMultiplier (default 1.0).

2. PropRegistry.cs — ScriptableObject containing a List<PropDefinition>; provides static server-side TryGet(int id, out PropDefinition) by lazily caching a dictionary. Loaded once at server boot from Resources or Addressables; for now use Resources.Load and document the path.

3. PropTransformController.cs — NetworkBehaviour. Owner-only Update polls the transform key (E by default). Raycasts forward up to 4m on a "Prop" layer. On hit, calls a [ServerRpc] CmdTryTransform(int targetId, Vector3 hitPoint). Server validates: registry lookup, distance sanity check, role check (must be on Props team — for now stub MatchState.Server.IsProp returning true; mark with TODO Phase 4), cooldown (2 seconds, server-tracked). On success, sends [ObserversRpc(BufferLast = true)] RpcApplyTransform(meshId, materialId, scale) which updates the local MeshFilter/MeshRenderer/scale. BufferLast ensures late joiners see the right mesh.

4. Delete PropTransformMarker.cs.

B) Combat (client/Assets/_Project/Code/Gameplay/Combat/):

1. WeaponConfig.cs — ScriptableObject: float Damage, float FireRate, float Range, int FriendlyFireDamageOnProp (small), int SelfDamageOnMissedShot (e.g. 5).

2. HitscanWeapon.cs — NetworkBehaviour. Owner-side: client fires immediately for VFX feel. Sends [ServerRpc] CmdFire(uint clientTick, Vector3 origin, Vector3 direction). Server-side: validates fire rate, performs the raycast at server time (lag-comp will come in a later phase — leave a TODO), applies damage via the target's IDamageable. If the ray missed everything, deduct SelfDamageOnMissedShot from the shooter (Hunter friendly-fire-on-self deterrent).

3. IDamageable.cs — interface with `void TakeDamage(float amount, NetworkConnection source)`.

4. Health.cs — NetworkBehaviour implementing IDamageable. Server-authoritative. Networked SyncVar<float> CurrentHealth. On reaching 0: invokes a server event `OnDeath` (declare it; wiring to MatchFlow happens Phase 4).

5. Delete CombatMarker.cs.

Tests aren't trivial in Unity, but write at least one EditMode test under client/Assets/_Project/Tests/EditMode/ for PropRegistry.TryGet (assembly definition needed; create PropHunt.Tests.asmdef referencing PropHunt and the test framework).

Update docs/unity-setup.md with: how to create a layer named "Prop", how to create a sample PropDefinition asset, how to populate a PropRegistry.

Commit as "feat(gameplay): prop transformation and hitscan combat".
```

**Verify before continuing:** Unity test runner passes the EditMode test. Manually: hit E while looking at a tagged object, transform mesh updates for all clients.

---

## Phase 4 — Match flow & round state

```
Read CLAUDE.md.

Implement the match state machine.

Files in client/Assets/_Project/Code/Gameplay/MatchFlow/:

1. MatchPhase.cs — enum: Lobby, Hiding, Hunting, RoundEnd, MatchEnd.

2. MatchConfig.cs — ScriptableObject: int RoundsPerMatch (6), float HidingSeconds (30), float HuntingSeconds (300), int MaxPlayers (12), int HuntersPerMatch (4).

3. MatchState.cs — NetworkBehaviour, exists once on the server. SyncVar phase, SyncVar roundNumber, SyncVar phaseEndsAtTick. Server methods: StartMatch(), AdvancePhase(), EndRound(winner), AssignRoles(). Server static accessor MatchState.Server with IsProp(NetworkConnection conn), IsHunter(NetworkConnection conn). Wire the OnDeath event from Health to a server method PlayerDied(conn) that decrements alive-prop count and ends the round if all props dead.

4. RoleAssigner.cs — server-only utility. Given a list of NetworkConnections and a MatchConfig, deterministically assigns 4 hunters and 8 props using a seeded Random (seed = matchId hash, so it's reproducible for replays).

5. PhaseTimer.cs — server-only MonoBehaviour-less helper class. Tick-based countdown. Notifies MatchState when phase ends.

6. Delete MatchFlowMarker.cs.

Update PropTransformController to actually call MatchState.Server.IsProp instead of the Phase 3 stub. Remove the TODO.

Add EditMode tests for RoleAssigner: same seed → same assignment; ratios are exactly 4/8; no player gets both roles.

Commit as "feat(match): round state machine and role assignment".
```

**Verify before continuing:** EditMode tests pass. Manually: start a Host with 2 fake clients (or use FishNet's ClientHostStart), confirm phase transitions log correctly with timer.

---

## Phase 5 — Backend skeleton (auth, profile)

```
Read CLAUDE.md.

Stand up two Go services: auth-svc and profile-svc. Use chi router, slog logging, envconfig for config.

Shared packages in server/internal/:

1. internal/db/postgres.go — opens a *pgxpool.Pool from env DATABASE_URL. Migration runner using golang-migrate (embed migrations via go:embed).

2. internal/httpx/server.go — small wrapper that sets up chi with /healthz, request logging middleware, panic recovery, and a graceful Shutdown(ctx).

3. internal/auth/jwt.go — issue and verify HS256 JWTs. Sign key from env JWT_SIGNING_KEY (min 32 bytes; refuse to start if shorter).

auth-svc (server/cmd/auth-svc/):

- POST /v1/auth/email/register — body {email, password}. Bcrypt-hash, insert into users table.
- POST /v1/auth/email/login — body {email, password}. Verify, issue JWT (15 min) + refresh token (30 days, stored hashed in db).
- POST /v1/auth/refresh — body {refresh_token}. Validate, rotate, issue new pair.
- POST /v1/auth/logout — invalidates refresh token.
- Migrations under cmd/auth-svc/migrations/: 0001_users.sql with id (uuid pk), email (citext unique), password_hash, created_at; 0002_refresh_tokens.sql with id, user_id, token_hash, expires_at, revoked_at.
- Tests in cmd/auth-svc/*_test.go using a test DB via testcontainers-go OR a stub interface — pick the lighter path (stub interface) and document why.

profile-svc (server/cmd/profile-svc/):

- All routes require valid JWT (middleware uses internal/auth).
- GET /v1/profile/me — returns username, avatar_url, mmr, created_at.
- PATCH /v1/profile/me — body {username?, avatar_url?}. Validate username [3-20] chars, alphanumeric + underscore.
- Migration 0001_profiles.sql: id (uuid pk, references users), username (citext unique), avatar_url, mmr_rating (default 1500), mmr_deviation (default 350), mmr_volatility (default 0.06), created_at.

Update server/Makefile with: build (builds all cmd/*), test (go test ./...), run-auth, run-profile, migrate-auth, migrate-profile.

Add docker-compose.yml at the repo root with services: postgres:15, redis:7, auth-svc, profile-svc — for local dev.

Commit as "feat(server): auth and profile services with jwt".

Verify with: `go test ./...` from server/, then `docker compose up --build`, then curl through a register → login → /v1/profile/me happy path. Show me the curl commands in the commit message body.
```

**Verify before continuing:** All Go tests pass, `docker compose up` brings everything healthy, manual curl flow works.

---

## Phase 6 — Matchmaking & MMR

```
Read CLAUDE.md.

Implement Glicko-2 and a basic matchmaker.

1. server/internal/glicko/glicko.go — full Glicko-2 implementation. Functions:
   - type Rating struct { R, RD, Sigma float64 }
   - DefaultRating() Rating  (1500, 350, 0.06)
   - Update(player Rating, opponents []Rating, scores []float64) Rating  (scores: 1=win, 0.5=draw, 0=loss)
   - Implement the full algorithm from Glickman's 2012 paper, including the iterative volatility step. Constants: tau = 0.5, epsilon = 0.000001.
   - Tests in glicko_test.go using the worked example from Glickman's paper to verify correctness to 4 decimal places.

2. server/cmd/mmr-svc/ — service that:
   - POST /v1/mmr/match-result (internal, called by match-svc): body {match_id, results: [{player_id, score}]}. Recomputes ratings, writes to profiles table.
   - GET /v1/leaderboard?limit=100 — top-N from a Redis sorted set keyed by mmr_rating.
   - On startup, reconcile: scan profiles, rebuild Redis sorted set if missing.

3. server/cmd/matchmaker/ — Open Match integration:
   - This phase only stubs Open Match. Implement a SIMPLE in-process matchmaker first:
     * POST /v1/queue/join — body {jwt}. Adds ticket to in-memory queue with player's MMR.
     * Background goroutine every 5s: groups 12 players within MMR window of 200, calls match-svc to create the match (match-svc will be added in Phase 7; for now log "would create match: [ids]").
     * GET /v1/queue/status — returns current ticket state for the caller.
   - Document the Open Match migration path at server/cmd/matchmaker/MIGRATION.md — what changes when we move to real Open Match.

4. Update profile-svc /v1/profile/me to also return rank percentile (compute from Redis sorted set).

5. Wire docker-compose.yml to include mmr-svc and matchmaker.

Commit as "feat(server): glicko-2 mmr and basic matchmaker".

Verify: `go test ./internal/glicko -v` passes the worked-example test. Manual queue-join flow with two test users.
```

**Verify before continuing:** Glicko tests match Glickman's paper. Two queued users with similar MMR get matched (logged) within 5 seconds.

---

## Phase 7 — Dedicated server build & Agones

```
Read CLAUDE.md.

This phase has TWO halves: the headless Unity server build, and the Agones integration.

A) Headless Unity server (gameserver/):

1. gameserver/Dockerfile — multi-stage. Stage 1: receive a built Linux server binary as an input (we can't build Unity here; document the manual Unity build step in docs/server-build.md). Stage 2: ubuntu:22.04 + minimal libc deps + the binary, exposing UDP port 7777. ENTRYPOINT runs the server with -batchmode -nographics -logFile /dev/stdout.

2. docs/server-build.md — manual Unity steps to produce a Linux Server build (Build Profile → Dedicated Server → Linux x86_64), output to gameserver/build/.

3. gameserver/build.sh — script that takes a path to the Unity-built binary, copies into the Docker context, builds the image with tag prophunt-gameserver:dev.

B) Agones integration:

1. Add the Agones Unity SDK to client/Assets via OpenUPM (document the manual step).

2. client/Assets/_Project/Code/Networking/AgonesIntegration.cs — server-only NetworkBehaviour:
   - On Awake (only if running headless): connect to Agones sidecar, call Ready() once FishNet ServerManager fires Started.
   - Periodic Health() ping every 2 seconds.
   - On match end: call Shutdown().
   - All Agones calls fire-and-forget with error logging — never block the game loop.

3. deploy/agones/gameserver.yaml — Agones GameServer template referencing the prophunt-gameserver image. UDP port 7777, container CPU/mem requests sized for one match (request: 250m / 256Mi, limit: 1000m / 1Gi).

4. deploy/agones/fleet.yaml — Fleet of 5 replicas for dev. Strategy: RollingUpdate.

5. deploy/agones/fleet-autoscaler.yaml — buffer-based autoscaler keeping 2 Ready servers.

6. deploy/k8s/README.md — exact commands to: install Agones via Helm on a kind/minikube cluster, apply the fleet, watch GameServer state, allocate one for testing.

Commit as "feat(gameserver): headless build + agones integration".

Verify: `kubectl apply -f deploy/agones/` on a local kind cluster gets a Ready fleet. Allocate one and connect to it from the Unity client manually. Document the test in deploy/k8s/README.md.
```

**Verify before continuing:** A local kind cluster runs an Agones Fleet, you can allocate one, and a Unity client connects to it.

---

## Phase 8 — Touch controls & tablet builds

```
Read CLAUDE.md.

Implement on-screen touch controls and platform-conditional input switching.

1. Install Unity Input System if not yet (manual step — document in docs/unity-setup.md).

2. client/Assets/_Project/Settings/InputActions.inputactions — manual Unity asset; document the exact actions in docs/input-actions.md:
   - Action Map "Player": Move (Vector2), Look (Vector2), Jump (Button), Sprint (Button), Fire (Button), Transform (Button), Taunt (Button).
   - Control Schemes: KeyboardMouse, Gamepad, Touch.

3. client/Assets/_Project/Code/Platform/Input/InputSchemeRouter.cs — detects active devices on startup and on device-change events. Routes to the right scheme. Exposes IsTouchActive (bool) for the UI layer.

4. client/Assets/_Project/Code/UI/TouchControls/:
   - VirtualJoystick.cs — UGUI behaviour, Image-based, drag-from-anywhere within its zone, normalized output.
   - TouchControlsCanvas.cs — Canvas root that activates only when InputSchemeRouter.IsTouchActive. Two joysticks (move-left, look-right), Fire button bottom-right (large), Jump/Transform/Taunt buttons in safe zones.
   - SafeAreaFitter.cs — adjusts RectTransform to Screen.safeArea each frame (for iPad notch / Android cutouts).
   - Delete TouchControlsMarker.cs.

5. client/Assets/_Project/Code/Platform/Input/QualityProfile.cs — sets URP asset + dynamic resolution scale based on platform & device tier. Tiers from CLAUDE.md doc: HighPC, MidPC, iPadPro, iPadAir, LowAndroid. Use SystemInfo to detect.

6. docs/build-tablet.md — exact steps for iOS (Xcode export + sign with Fastlane) and Android (AAB) builds.

7. Update PlayerInput.cs from Phase 2 to read from the InputActionAsset instead of polling raw axes.

Commit as "feat(client): touch controls and tablet build pipeline".
```

**Verify before continuing:** Build to an iPad or Android tablet. Touch controls visible only on touch devices, joysticks work, no overlap with safe area.

---

## Phase 9 — CI/CD

```
Read CLAUDE.md.

Set up GitHub Actions.

1. .github/workflows/server-ci.yml — on push and PR:
   - Job: lint (golangci-lint), test (go test -race ./...), build (go build ./...).
   - Cache Go modules.

2. .github/workflows/client-ci.yml — on push and PR:
   - Use game-ci/unity-builder to compile the Unity project and run EditMode tests.
   - Targets: StandaloneWindows64, StandaloneOSX, StandaloneLinux64, iOS, Android.
   - Mark all but Windows as continue-on-error: true initially, since signing isn't set up yet.
   - Document required secrets in .github/SECRETS.md (UNITY_LICENSE, UNITY_EMAIL, UNITY_PASSWORD).

3. .github/workflows/gameserver-ci.yml — on push to main:
   - Build the Linux server with game-ci, then build and push the Docker image to ghcr.io.
   - Tag with both `latest` and the short SHA.

4. .github/workflows/server-deploy.yml — manual workflow_dispatch:
   - Inputs: environment (dev|staging|prod), services (multi-select).
   - Builds Docker images for selected services, pushes to ghcr.io, applies Helm charts in deploy/helm/.

5. deploy/helm/ — minimal Helm charts for auth-svc, profile-svc, mmr-svc, matchmaker. Values per-service: image, replicas, env, resources, ingress.

6. .github/PULL_REQUEST_TEMPLATE.md — checklist for: tests added, CLAUDE.md status updated, docs updated.

Commit as "ci: github actions for server, client, gameserver".

Verify: push to a feature branch, confirm all jobs run (some will fail without secrets — that's expected for now).
```

**Verify before continuing:** Server CI passes on push. Client CI runs (may need secrets; document what's missing).

---

## Phase 10 — Anti-cheat & telemetry

```
Read CLAUDE.md.

Final hardening pass.

Server-side validators (client/Assets/_Project/Code/Networking/AntiCheat/):

1. MovementValidator.cs — invoked on every server-received MoveData. Checks: max speed not exceeded (with small tolerance), position delta vs tick delta, no teleports >5m. On violation: log, increment violation counter, kick at threshold (10 violations / minute).

2. FireRateValidator.cs — per-player tick window. Rejects shots that would exceed the configured fire rate.

3. LineOfSightValidator.cs — re-runs the shot raycast on the server using rewound positions (lag-comp from Phase 2 architecture). For now: simple non-rewound raycast; mark with TODO for proper rewinding.

4. AntiCheatTelemetry.cs — collects violation events and posts to telemetry-svc.

5. Delete AntiCheatMarker.cs.

New service: server/cmd/telemetry-svc/

- POST /v1/events — accepts batched events from game servers (with shared-secret auth header, env TELEMETRY_INGEST_KEY).
- Writes to a `events` table partitioned by day. Schema: id, ts, kind, player_id (nullable), match_id (nullable), payload (jsonb).
- GET /v1/events/recent — admin endpoint, JWT-protected, requires admin role claim.

Document the BigQuery export path in docs/telemetry.md (a future cron job will dump partitions to GCS → BigQuery; do not implement yet).

Update gameserver Dockerfile to inject TELEMETRY_INGEST_KEY and TELEMETRY_URL via env.

Commit as "feat(anti-cheat): server-side validators and telemetry pipeline".

Update CLAUDE.md status section: mark all phases [x]. Add a "Known TODOs" section listing: lag-comp rewinding for LineOfSightValidator, BigQuery export, real Open Match migration.
```

---

## After all phases

You now have a runnable vertical-slice + backend stack. From here, the work is **content and tuning**, which is iterative and best done in Unity directly rather than via Claude Code:

- Build out maps in the Unity editor.
- Author PropDefinition assets and populate the PropRegistry.
- Tune movement, fire rate, damage, round timings.
- Stress-test matchmaking with bots.
- Add cosmetics, taunts, audio.

When you want Claude Code's help again, scope each request to a single subsystem — e.g., "implement bot fillers for casual mode" — and reference the relevant section of `CLAUDE.md`.
