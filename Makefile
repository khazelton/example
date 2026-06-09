# Load .env if present so make targets see PG_DSN etc.
ifneq (,$(wildcard .env))
include .env
export
endif

SLOT ?= wal_demo_slot
PSQL = docker exec -i wal_demo_pg psql -U postgres -d waldemo

.PHONY: help up down logs wait build vet consumer producer psql slots drop-slot clean

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

env: ## Create .env from example if missing
	@test -f .env || (cp .env.example .env && echo "created .env from .env.example")

up: env ## Start postgres (wal_level=logical) and wait until healthy
	docker compose up -d
	@$(MAKE) wait

wait: ## Block until postgres healthcheck passes
	@echo "waiting for postgres..."
	@until [ "$$(docker inspect -f '{{.State.Health.Status}}' wal_demo_pg 2>/dev/null)" = "healthy" ]; do sleep 1; done
	@echo "postgres healthy"

down: ## Stop postgres, keep volume
	docker compose down

clean: ## Stop postgres and delete the data volume
	docker compose down -v

logs: ## Tail postgres logs
	docker compose logs -f postgres

build: ## Build both binaries
	go build ./...

vet: ## go vet
	go vet ./...

consumer: env ## Run the consumer (ctrl-c for graceful shutdown + slot drop)
	go run ./cmd/consumer

producer: env ## Run the producer once (insert order + emit WAL message)
	go run ./cmd/producer

psql: ## Open psql in the container
	$(PSQL)

slots: ## List logical replication slots
	$(PSQL) -c "SELECT slot_name, plugin, active, restart_lsn, confirmed_flush_lsn FROM pg_replication_slots;"

drop-slot: ## Force-drop the slot (use if a consumer died without cleanup)
	$(PSQL) -c "SELECT pg_drop_replication_slot('$(SLOT)');"
