package service

import (
	"context"
	"derebit-index-tracker/internal/model"
	"strings"
)

const (
	defaultLimit = 100
	maxLimit     = 1000
)

type Repository interface {
	SaveIndexPrice(ctx context.Context, data model.IndexData) error
	GetAllByTicker(ctx context.Context, ticker string, offset int, limit int) ([]model.IndexData, error)
	GetLatestByTicker(ctx context.Context, ticker string) (model.IndexData, error)
	GetByDateRange(ctx context.Context, ticker string, from int64, to int64) ([]model.IndexData, error)
}

type Service struct {
	repo Repository
}

func New(r Repository) *Service {
	return &Service{repo: r}
}

func (s *Service) SaveIndexPrice(ctx context.Context, data model.IndexData) error {
	data.Ticker = normalizeTicker(data.Ticker)
	return s.repo.SaveIndexPrice(ctx, data)
}

func (s *Service) GetAllByTicker(ctx context.Context, ticker string, offset int, limit int) ([]model.IndexData, error) {
	if offset < 0 {
		offset = 0
	}

	if limit <= 0 {
		limit = defaultLimit
	} else if limit > maxLimit {
		limit = maxLimit
	}

	return s.repo.GetAllByTicker(ctx, normalizeTicker(ticker), offset, limit)
}

func (s *Service) GetLatestByTicker(ctx context.Context, ticker string) (model.IndexData, error) {
	return s.repo.GetLatestByTicker(ctx, normalizeTicker(ticker))
}

func (s *Service) GetByDateRange(ctx context.Context, ticker string, from int64, to int64) ([]model.IndexData, error) {
	if from > to {
		return nil, model.ErrInvalidRange
	}

	return s.repo.GetByDateRange(ctx, normalizeTicker(ticker), from, to)
}

func normalizeTicker(ticker string) string {
	return strings.ToLower(strings.TrimSpace(ticker))
}
