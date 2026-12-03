.PHONY: check-foundation format test test-e2e bench-session bench-matchmaking infra-up infra-down readiness

check-foundation:
	./scripts/verify-foundation.sh

format:
	gofmt -w $$(find . -name '*.go' -not -path './.git/*')
	cargo fmt --all

test:
	go test ./...
	cargo test --workspace

test-e2e:
	./scripts/test-e2e.sh

test-e2e-docker:
	SESSIONFORGE_DOCKER_E2E=1 ./scripts/test-e2e.sh

bench-session:
	CARGO_HOME=$$(if [ -d .cargo-home ]; then printf '%s' "$$PWD/.cargo-home"; fi) \
		cargo bench -p sessionforge-session --bench session_load --offline

bench-matchmaking:
	CARGO_HOME=$$(if [ -d .cargo-home ]; then printf '%s' "$$PWD/.cargo-home"; fi) \
		cargo bench -p sessionforge-matchmaking --bench matchmaking_load --offline

infra-up:
	docker compose --env-file .env -f deployments/docker-compose.yml up -d

infra-down:
	docker compose --env-file .env -f deployments/docker-compose.yml down

readiness:
	docker compose --env-file .env -f deployments/docker-compose.yml ps
