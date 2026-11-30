.PHONY: up up-migrate down migrate-create migrate-up migrate-down migrate-version migrate-force seed-admin

NAME ?=
VERSION ?=

-include .env
DATABASE_URL ?= postgres://postgres:password@localhost:5432/manufacturing?sslmode=disable
MIGRATE_DATABASE_URL ?= postgres://postgres:password@postgres:5432/manufacturing?sslmode=disable

up-migrate:
	docker compose up -d postgres migrate

up:
	docker compose up -d postgres

down:
	docker compose down

migrate-create:
	$(if $(NAME),,$(error NAME is required))
	docker run --rm \
		-v "$(CURDIR)/migrations:/migrations" \
		migrate/migrate \
		create -ext sql -dir /migrations -seq $(NAME)

migrate-up:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1 \
		-path=./migrations -database="$(DATABASE_URL)" up

migrate-down:
	docker compose run --rm migrate \
		-path=/migrations -database="$(MIGRATE_DATABASE_URL)" down 1

migrate-version:
	docker compose run --rm migrate \
		-path=/migrations -database="$(MIGRATE_DATABASE_URL)" version

migrate-force:
	$(if $(VERSION),,$(error VERSION is required))
	@docker compose run --rm migrate \
		-path=/migrations -database="$(MIGRATE_DATABASE_URL)" force $(VERSION)

seed-admin:
	go run ./cmd/seed-admin
