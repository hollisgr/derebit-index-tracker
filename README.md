# derebit-index-tracker

## config example:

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