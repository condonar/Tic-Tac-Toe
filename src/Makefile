include .env
export

export PROJECT_ROOT=$(shell pwd)

db-up:
	@docker compose up -d game-database

db-down:
	@docker compose down game-database

db-cleanup:
	@read -p "Очистить все volume файлы окружения? Опасность потери данных. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down game-database && \
		rm -rf ${PROJECT_ROOT}/out/pgdata && \
		echo "Файлы окружения очищены"; \
	else \
		echo "Очистка окружения отменена"; \
	fi

migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Отсутствует необходимый параметр seq. Пример make migrate-create seq=init"; \
		exit 1; \
	fi; \
	docker compose run --rm game-postgres-migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)"

migrate-up:
	@make migrate-action action=up

migrate-down:
	@make migrate-action action=down

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует необходимый параметр action. Пример make migrate-action seq=init"; \
		exit 1; \
	fi; \
	docker compose run --rm game-postgres-migrate \
		-path /migrations \
		-database postgres://${DATABASE_USER}:${DATABASE_PASSWORD}@game-database:5432/${POSTGRES_DB}?sslmode=disable \
		$(action)

game-build:
	@docker compose up -d --build game

game-start:
	@docker compose up -d game

game-stop:
	@docker compose down game