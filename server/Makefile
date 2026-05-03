.PHONY: build test fmt lint run-auth run-profile migrate-auth migrate-profile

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

# Migrations are normally run automatically by each service on startup.
# These targets boot the service in "migrate-only" mode, useful for CI or
# pre-deploy steps. Both require DATABASE_URL and JWT_SIGNING_KEY in the env.
migrate-auth:
	RUN_MIGRATIONS_ONLY=true go run ./cmd/auth-svc

migrate-profile:
	RUN_MIGRATIONS_ONLY=true go run ./cmd/profile-svc
