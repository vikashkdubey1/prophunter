# Prop Hunt

A cross-platform multiplayer Prop Hunt game targeting Windows, macOS, Linux, iPadOS, and Android tablets. Built on Unity 2022.3 LTS with Fish-Networking for server-authoritative gameplay, backed by a Go microservices stack (PostgreSQL, Redis, Open Match, Agones on Kubernetes) designed to scale toward ~50k peak CCU.

## Prerequisites

| Tool | Version | Purpose |
|---|---|---|
| Unity | 2022.3 LTS | Client & headless game-server builds |
| Go | 1.25+ | Backend microservices (transitive floor from `golang-migrate`) |
| Docker | latest stable | Local dev for backend + game-server image |
| kubectl | latest stable | Talking to local/remote Kubernetes (Agones) |

Optional but recommended: Unity Hub, `make`, `kind` (or Docker Desktop's Kubernetes) for local cluster work.

## Repo layout

```
client/                Unity project (Library/, Temp/, etc. gitignored)
  Assets/_Project/     all first-party assets and code
server/                Go monorepo of backend microservices
  cmd/                 one main.go per service
  internal/            shared packages (not importable externally)
deploy/                Helm charts, Agones manifests, raw k8s YAML
gameserver/            Dockerfile + scripts for the Unity headless server image
.github/workflows/     CI for client and server builds
```

See `CLAUDE.md` for the full layout and conventions.

## Run the client locally

1. Install Unity Hub and Unity 2022.3 LTS.
2. Open Unity Hub → **Add** → select the `client/` folder.
3. Open the project in Unity. Let it import (first time takes a few minutes).
4. Press **Play** in the editor. The client connects to a local server on `127.0.0.1` by default.

A standalone build is produced from Unity's **File → Build Settings**. CI builds are scripted later (see `gameserver/` for the headless server image).

## Run the server locally

From the repo root:

```bash
make server-build       # build all Go binaries
make server-test        # run all Go tests
cd server && make run-auth   # run the auth service (placeholder until implemented)
```

Each service in `server/cmd/<svc>/` builds to its own binary. Configuration is via environment variables only — no config files in the repo. Postgres and Redis are expected to be reachable; `docker compose` files for local infra land in a later phase.

## Contributing

1. Branch off `main` using `feat/<short-name>`, `fix/<short-name>`, or `chore/<short-name>`.
2. Follow the conventions in `CLAUDE.md` (C# style, Go style, networking rules).
3. Use [Conventional Commits](https://www.conventionalcommits.org/) for commit messages: `feat:`, `fix:`, `chore:`, `docs:`, `refactor:`, `test:`.
4. One logical change per commit. No "WIP" commits on `main`.
5. Open a PR; CI must pass before merge.
