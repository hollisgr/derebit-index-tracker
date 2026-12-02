package service_test

import (
	"context"
	"errors"
	"testing"

	"derebit-index-tracker/internal/model"
	"derebit-index-tracker/internal/service"
)

type mockRepo struct {
	lastTicker string
	lastOffset int
	lastLimit  int
	lastFrom   int64
	lastTo     int64

	latestItem model.IndexData
	latestErr  error
}

func (m *mockRepo) SaveIndexPrice(ctx context.Context, data model.IndexData) error {
	m.lastTicker = data.Ticker
	return nil
}

func (m *mockRepo) GetAllByTicker(ctx context.Context, ticker string, offset int, limit int) ([]model.IndexData, error) {
	m.lastTicker = ticker
	m.lastOffset = offset
	m.lastLimit = limit
	return []model.IndexData{}, nil
}

func (m *mockRepo) GetLatestByTicker(ctx context.Context, ticker string) (model.IndexData, error) {
	m.lastTicker = ticker
	return m.latestItem, m.latestErr
}

func (m *mockRepo) GetByDateRange(ctx context.Context, ticker string, from, to int64) ([]model.IndexData, error) {
	m.lastTicker = ticker
	m.lastFrom = from
	m.lastTo = to
	return []model.IndexData{}, nil
}

func TestService(t *testing.T) {
	ctx := context.Background()

	t.Run("normalizes ticker and clamps pagination", func(t *testing.T) {
		repo := &mockRepo{}
		svc := service.New(repo)

		_, err := svc.GetAllByTicker(ctx, "  BTC_USD ", -10, 5000)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.lastTicker != "btc_usd" {
			t.Errorf("expected normalized ticker btc_usd, got %s", repo.lastTicker)
		}
		if repo.lastOffset != 0 {
			t.Errorf("expected offset 0, got %d", repo.lastOffset)
		}
		if repo.lastLimit != 1000 {
			t.Errorf("expected max limit 1000, got %d", repo.lastLimit)
		}
	})

	t.Run("applies default limit when zero", func(t *testing.T) {
		repo := &mockRepo{}
		svc := service.New(repo)

		_, _ = svc.GetAllByTicker(ctx, "eth_usd", 0, 0)
		if repo.lastLimit != 100 {
			t.Errorf("expected default limit 100, got %d", repo.lastLimit)
		}
	})

	t.Run("maps postgres.ErrNotFound to service.ErrNotFound", func(t *testing.T) {
		repo := &mockRepo{latestErr: model.ErrNotFound}
		svc := service.New(repo)

		_, err := svc.GetLatestByTicker(ctx, "btc_usd")
		if !errors.Is(err, model.ErrNotFound) {
			t.Errorf("expected service.ErrNotFound, got %v", err)
		}
	})

	t.Run("returns ErrInvalidRange when from > to", func(t *testing.T) {
		repo := &mockRepo{}
		svc := service.New(repo)

		_, err := svc.GetByDateRange(ctx, "btc_usd", 2000, 1000)
		if !errors.Is(err, model.ErrInvalidRange) {
			t.Errorf("expected service.ErrInvalidRange, got %v", err)
		}
	})
}
