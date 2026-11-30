.PHONY: check-foundation format test test-e2e infra-up infra-down readiness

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

infra-up:
	docker compose --env-file .env -f deployments/docker-compose.yml up -d

infra-down:
	docker compose --env-file .env -f deployments/docker-compose.yml down

readiness:
	docker compose --env-file .env -f deployments/docker-compose.yml ps
