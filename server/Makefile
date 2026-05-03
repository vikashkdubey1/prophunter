.PHONY: build test fmt lint run-auth run-profile run-mmr run-matchmaker run-telemetry \
        migrate-auth migrate-profile migrate-telemetry

build:
	go build ./...

test:
	go test ./...

fmt:
	go fmt ./...

lint:
	go vet ./...

run-auth:
	go run ./cmd/auth-svc

run-profile:
	go run ./cmd/profile-svc

run-mmr:
	go run ./cmd/mmr-svc

run-matchmaker:
	go run ./cmd/matchmaker

run-telemetry:
	go run ./cmd/telemetry-svc

# Migrations are normally run automatically by each service on startup.
# These targets boot the service in "migrate-only" mode, useful for CI
# or pre-deploy steps. All require DATABASE_URL (and JWT_SIGNING_KEY for
# the services that take it) in the env.
migrate-auth:
	RUN_MIGRATIONS_ONLY=true go run ./cmd/auth-svc

migrate-profile:
	RUN_MIGRATIONS_ONLY=true go run ./cmd/profile-svc

migrate-telemetry:
	RUN_MIGRATIONS_ONLY=true go run ./cmd/telemetry-svc
