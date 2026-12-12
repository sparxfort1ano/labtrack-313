export PROJECT_ROOT=${shell pwd}

.DEFAULT_GOAL := help

DC = docker compose -p labtrack-env -f docker-compose.yml --env-file .env

env-up: ## Env: Launch Postgres
	@$(DC) up -d --wait labtrack-postgres

env-down: ## Env: Stop Postgres
	@$(DC) stop labtrack-postgres labtrack-port-forward

env-cleanup: ## Env: Remove containers and volumes
	@read -p "Очистить все volume файлы окружения labtrack? Опасность утери данных. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		$(DC) down -v && \
		echo "Файлы окружения очищены"; \
	else \
		echo "Очистка окружения отменена"; \
	fi

port-forwarder: ## Env: Start the socat container (for local testing only)
	@$(DC) up -d labtrack-port-forward

port-close: ## Env: Stop the socat container
	@$(DC) stop labtrack-port-forward

run: ## Go: Run the app locally (for development)
	@set -a && . ./.env && set +a && \
	export POSTGRES_HOST=localhost && \
	export HTTP_ADDR=:$$HTTP_PORT && \
	export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	go mod tidy && \
	go run ./cmd/labtrack

deploy: ## Go: Build and start the app in Docker
	@$(DC) up -d --build --wait labtrack

undeploy: ## Go: Stop the app in Docker
	@$(DC) stop labtrack


ps: ## Util: View running services
	@$(DC) ps

logs: ## Util: Follow app logs in Docker
	@$(DC) logs -f labtrack

go-get: ## Util: go get (make go-get path=github.com/pkg/name)
	@if [ -z "$(path)" ]; then \
		echo "Отсутствует необходимый параметр path. Пример: make go-get path=github.com/jackc/pgx/v5"; \
		exit 1; \
	fi; \
	go get $(path)

migration: ## Util: create a migration (make migration name=add_something)
	@if [ -z "$(name)" ]; then \
		echo "Отсутствует параметр name. Пример: make migration name=add_something"; \
		exit 1; \
	fi; \
		go run github.com/pressly/goose/v3/cmd/goose@latest \
		-dir migrations \
		create -s $(name) sql

help: ## Show help for commands
	@echo "=== Help ==="
	@echo ""
	@echo "Available commands:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)