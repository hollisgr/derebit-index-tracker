package postgres

import (
	"context"
	"derebit-index-tracker/internal/model"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Storage {
	return &Storage{
		db: db,
	}
}

func (s *Storage) SaveIndexPrice(ctx context.Context, data model.IndexData) error {
	query := `
		INSERT INTO price_records (
			ticker,
			price,
			timestamp
		)
		VALUES (
			@ticker,
			@price,
			@timestamp
		)
	`

	args := pgx.NamedArgs{
		"ticker":    data.Ticker,
		"price":     data.Price,
		"timestamp": data.Timestamp,
	}

	tag, err := s.db.Exec(ctx, query, args)
	if err != nil {
		return fmt.Errorf("db: save index price err: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("db: save index price err: no rows affected")
	}

	return nil
}

func (s *Storage) GetAllByTicker(ctx context.Context, ticker string, offset int, limit int) ([]model.IndexData, error) {
	query := `
		SELECT 
			id,
			ticker,
			price,
			timestamp
		FROM price_records
		WHERE ticker = @ticker
		ORDER BY id DESC
		OFFSET @offset
		LIMIT @limit
	`

	args := pgx.NamedArgs{
		"ticker": ticker,
		"offset": offset,
		"limit":  limit,
	}

	rows, err := s.db.Query(ctx, query, args)
	if err != nil {
		return nil, fmt.Errorf("db: get all by ticker query err: %w", err)
	}

	res, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.IndexData])
	if err != nil {
		return nil, fmt.Errorf("db: get all by ticker collect err: %w", err)
	}

	return res, nil
}

func (s *Storage) GetLatestByTicker(ctx context.Context, ticker string) (model.IndexData, error) {
	query := `
		SELECT 
			id,
			ticker,
			price,
			timestamp
		FROM price_records
		WHERE ticker = @ticker
		ORDER BY timestamp DESC
		LIMIT 1
	`

	args := pgx.NamedArgs{
		"ticker": ticker,
	}

	rows, err := s.db.Query(ctx, query, args)
	if err != nil {
		return model.IndexData{}, fmt.Errorf("db: get latest by ticker query err: %w", err)
	}

	res, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[model.IndexData])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.IndexData{}, fmt.Errorf("db: get latest by ticker collect err: %w", model.ErrNotFound)
		}
		return model.IndexData{}, fmt.Errorf("db: get latest by ticker collect err: %w", err)
	}
	return res, nil
}

func (s *Storage) GetByDateRange(ctx context.Context, ticker string, from int64, to int64) ([]model.IndexData, error) {
	query := `
		SELECT
			id,
			ticker,
			price,
			timestamp
		FROM
			price_records
		WHERE ticker = @ticker
		  AND timestamp BETWEEN @from AND @to
		ORDER BY id ASC
	`

	args := pgx.NamedArgs{
		"ticker": ticker,
		"from":   from,
		"to":     to,
	}

	rows, err := s.db.Query(ctx, query, args)
	if err != nil {
		return nil, fmt.Errorf("db: get by date range query err: %w", err)
	}

	res, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.IndexData])
	if err != nil {
		return nil, fmt.Errorf("db: get by date range collect err: %w", err)
	}

	return res, nil
}
