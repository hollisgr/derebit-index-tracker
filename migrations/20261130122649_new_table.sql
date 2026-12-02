-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS price_records (
    id BIGSERIAL PRIMARY KEY,
    ticker TEXT NOT NULL,
    price DOUBLE PRECISION NOT NULL,
    timestamp BIGINT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_price_records_ticker_timestamp
    ON price_records (ticker, timestamp);

CREATE INDEX IF NOT EXISTS idx_price_records_ticker_id
    ON price_records (ticker, id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_price_records_ticker_timestamp;
DROP INDEX IF EXISTS idx_price_records_ticker_id;
DROP TABLE IF EXISTS price_records;
-- +goose StatementEnd
