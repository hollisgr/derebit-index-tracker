# Deribit Index Price Tracker

A Go (1.27+) service using `gin-gonic/gin` that fetches cryptocurrency index prices (`btc_usd`, `eth_usd`) from [Deribit](https://deribit.com) at configurable intervals and stores them in PostgreSQL 16 via `pgxpool`. Managed with Docker Compose, `goose` migrations, and `cleanenv`.

## Config example 

```
LISTEN_PORT=8080
DOCKER_SERVICE_PORT=8001

PSQL_HOST=index-tracker-db
PSQL_PORT=5432
PSQL_NAME=index-tracker-db
PSQL_USER=postgres
PSQL_PASSWORD=postgres
DOCKER_PSQL_PORT=25432

DERIBIT_BASE_URL=https://deribit.com
DERIBIT_TICKERS=btc_usd,eth_usd
DERIBIT_POLL_INTERVAL=1m
DERIBIT_REQUEST_TIMEOUT=10s
```

## Quick Start (Docker Compose)

1. Create a `.env` file from the configuration template.
2. Run `docker compose up --build -d` to spin up PostgreSQL, apply schema migrations, start periodic polling, and launch the API at `http://localhost:8001`.
3. Run tests with race detection: `go test -v -race ./...`

## API Reference

All endpoints take a case-insensitive `ticker` query parameter (e.g., `btc_usd`):

* **GET `/api/v1/prices`** — Get all saved prices (supports `limit` and `offset` pagination).
* **GET `/api/v1/prices/latest`** — Get the most recent price record.
* **GET `/api/v1/prices/filter`** — Filter prices by Unix timestamp range (`from` and `to`).

## Key Design Decisions
* **Go Stack Adaptation:** The service is implemented in Go as an idiomatic alternative to the reference Python stack (`FastAPI` + `Celery` + `aiohttp`), replacing external task brokers with lightweight concurrent goroutines (`time.Ticker` + `sync.WaitGroup`), `gin-gonic/gin` for HTTP routing, and `net/http` with `context` timeouts for the Deribit client.
* **Clean Architecture:** Separates transport, domain service, Postgres storage, Deribit client, and poller layers with consumer-side interfaces.
* **Response Models Separation:** Domain models (`model.IndexData`) are kept free of JSON tags and mapped to dedicated HTTP response structs (`indexDataResponse` in `internal/handler/response.go`), preventing internal fields like `ID` from leaking into the API.
* **Graceful Shutdown & No Global State:** Explicit dependency injection with `context` cancellation and clean `SIGINT`/`SIGTERM` handling.
* **Concurrent Polling:** Fetches multiple tickers concurrently using `sync.WaitGroup` and an immediate initial startup fetch.
* **Safe Pagination & Indexing:** Uses composite indexes on `(ticker, timestamp)` for fast date-range filtering and latest price lookups, and `(ticker, id)` for ordered pagination with enforced limit boundaries (`default: 100`, `max: 1000`).
