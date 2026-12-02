package deribit_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	deribit "derebit-index-tracker/internal/client/derebit"
	"derebit-index-tracker/internal/config"
)

func TestClient_GetIndexPrice(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/v2/public/get_index_price" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}
			if got := r.URL.Query().Get("index_name"); got != "btc_usd" {
				t.Errorf("expected index_name=btc_usd, got %s", got)
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","result":{"index_price":95123.45,"estimated_delivery_price":95120.0}}`))
		}))
		defer srv.Close()

		client := deribit.New(config.DeribitConfig{
			BaseURL:        srv.URL,
			RequestTimeout: 2 * time.Second,
		})

		price, err := client.GetIndexPrice(context.Background(), "BTC_USD")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if price != 95123.45 {
			t.Errorf("expected 95123.45, got %f", price)
		}
	})

	t.Run("non-200 status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		client := deribit.New(config.DeribitConfig{
			BaseURL:        srv.URL,
			RequestTimeout: 2 * time.Second,
		})

		if _, err := client.GetIndexPrice(context.Background(), "btc_usd"); err == nil {
			t.Fatal("expected error for 500 status, got nil")
		}
	})

	t.Run("api error payload", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","error":{"code":10001,"message":"invalid index_name"}}`))
		}))
		defer srv.Close()

		client := deribit.New(config.DeribitConfig{
			BaseURL:        srv.URL,
			RequestTimeout: 2 * time.Second,
		})

		if _, err := client.GetIndexPrice(context.Background(), "unknown"); err == nil {
			t.Fatal("expected error for api error payload, got nil")
		}
	})
}
