# Manufacturing Prototype Backend

Go API for the Manufacturing Prototype. These steps start the API and PostgreSQL database on your computer.

## Requirements

- Go 1.25 or newer
- Docker with Docker Compose

## Configure the backend

Create a `.env` file in the `manufacturing-api` directory with local development settings:

```env
PORT=8080
DATABASE_URL=postgres://postgres:password@localhost:5432/manufacturing?sslmode=disable
MIGRATE_DATABASE_URL=postgres://postgres:password@postgres:5432/manufacturing?sslmode=disable
WORKER=3
WORKER_TIMEOUT=5
API_TIMEOUT=10
JWT_SECRET=replace-with-a-random-secret-at-least-32-characters
HASH_SECRET=replace-with-another-random-secret-at-least-32-characters
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=change-this-local-password
```

Use private values for local secrets and do not commit your `.env` file.

## Start PostgreSQL and run migrations

From the `manufacturing-api` directory:

```bash
docker compose up -d postgres
docker compose --profile tools run --rm migrate
```

The database is available at `localhost:5432`. To stop the database container, run `docker compose down`.

## Start the API

In the `manufacturing-api` directory, run:

```bash
go run ./cmd/api
```

The API listens on [http://localhost:8080](http://localhost:8080). Check that it is ready with:

```bash
curl http://localhost:8080/api/v1/health
```

The response should be `{"status":"OK"}`.

## Create the local admin user (optional)

After configuring `ADMIN_EMAIL` and `ADMIN_PASSWORD` in `.env`, run:

```bash
go run ./cmd/seed-admin
```
