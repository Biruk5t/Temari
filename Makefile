.PHONY: migrate test-rls build run dev-proxy

DB_NAME ?= temarilink_db

migrate:
	@for f in migrations/*.sql; do \
		echo "applying $$f"; \
		psql -h localhost -U postgres -d $(DB_NAME) -f $$f || exit 1; \
	done

test-rls:
	./scripts/test_rls_isolation.sh

build:
	go build -o bin/server ./cmd/server

run: build
	./bin/server

dev-proxy:
	caddy run --config Caddyfile.dev --adapter caddyfile
