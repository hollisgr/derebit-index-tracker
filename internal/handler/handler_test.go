package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"derebit-index-tracker/internal/handler"
	"derebit-index-tracker/internal/model"

	"github.com/gin-gonic/gin"
)

type mockService struct {
	allItems   []model.IndexData
	allErr     error
	lastOffset int
	lastLimit  int

	latestItem model.IndexData
	latestErr  error

	rangeItems []model.IndexData
	rangeErr   error
	lastFrom   int64
	lastTo     int64
}

func (m *mockService) GetAllByTicker(ctx context.Context, ticker string, offset int, limit int) ([]model.IndexData, error) {
	m.lastOffset = offset
	m.lastLimit = limit
	return m.allItems, m.allErr
}

func (m *mockService) GetLatestByTicker(ctx context.Context, ticker string) (model.IndexData, error) {
	return m.latestItem, m.latestErr
}

func (m *mockService) GetByDateRange(ctx context.Context, ticker string, from int64, to int64) ([]model.IndexData, error) {
	m.lastFrom = from
	m.lastTo = to
	return m.rangeItems, m.rangeErr
}

func setupRouter(svc handler.Service) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := handler.New(svc)
	h.RegisterRoutes(r)
	return r
}

func TestHandler_GetAllByTicker(t *testing.T) {
	t.Run("success with pagination params", func(t *testing.T) {
		svc := &mockService{
			allItems: []model.IndexData{
				{ID: 1, Ticker: "btc_usd", Price: 95000.5, Timestamp: 1733100000},
			},
		}
		router := setupRouter(svc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/prices?ticker=btc_usd&offset=10&limit=50", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}
		if svc.lastOffset != 10 || svc.lastLimit != 50 {
			t.Errorf("expected offset=10, limit=50, got offset=%d, limit=%d", svc.lastOffset, svc.lastLimit)
		}

		var body []map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if len(body) != 1 || body[0]["ticker"] != "btc_usd" {
			t.Errorf("unexpected response body: %v", body)
		}
		if _, hasID := body[0]["id"]; hasID {
			t.Errorf("internal field 'id' must not leak into JSON response")
		}
	})

	t.Run("missing ticker returns 400", func(t *testing.T) {
		router := setupRouter(&mockService{})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/prices", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}
	})

	t.Run("invalid limit returns 400", func(t *testing.T) {
		router := setupRouter(&mockService{})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/prices?ticker=btc_usd&limit=abc", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}
	})
}

func TestHandler_GetLatestByTicker(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := &mockService{
			latestItem: model.IndexData{
				ID:        42,
				Ticker:    "eth_usd",
				Price:     3450.75,
				Timestamp: 1733100060,
			},
		}
		router := setupRouter(svc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/prices/latest?ticker=eth_usd", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if body["ticker"] != "eth_usd" || body["price"] != 3450.75 {
			t.Errorf("unexpected response body: %v", body)
		}
	})

	t.Run("not found returns 404", func(t *testing.T) {
		svc := &mockService{
			latestErr: model.ErrNotFound,
		}
		router := setupRouter(svc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/prices/latest?ticker=btc_usd", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status 404, got %d", rec.Code)
		}
	})

	t.Run("internal error returns 500", func(t *testing.T) {
		svc := &mockService{
			latestErr: errors.New("unexpected db error"),
		}
		router := setupRouter(svc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/prices/latest?ticker=btc_usd", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("expected status 500, got %d", rec.Code)
		}
	})
}

func TestHandler_GetByDateRange(t *testing.T) {
	t.Run("open upper bound defaults to MaxInt64", func(t *testing.T) {
		svc := &mockService{
			rangeItems: []model.IndexData{},
		}
		router := setupRouter(svc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/prices/filter?ticker=btc_usd&from=1733100000", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}
		if svc.lastFrom != 1733100000 || svc.lastTo != math.MaxInt64 {
			t.Errorf("expected from=1733100000, to=MaxInt64, got from=%d, to=%d", svc.lastFrom, svc.lastTo)
		}
	})

	t.Run("invalid range returns 400", func(t *testing.T) {
		svc := &mockService{
			rangeErr: model.ErrInvalidRange,
		}
		router := setupRouter(svc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/prices/filter?ticker=btc_usd&from=2000&to=1000", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}
	})
}
