package poller_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"derebit-index-tracker/internal/config"
	"derebit-index-tracker/internal/model"
	"derebit-index-tracker/internal/worker/poller"
)

type mockFetcher struct {
	prices map[string]float64
	errs   map[string]error
}

func (m *mockFetcher) GetIndexPrice(ctx context.Context, ticker string) (float64, error) {
	if err, ok := m.errs[ticker]; ok {
		return 0, err
	}
	return m.prices[ticker], nil
}

type mockSaver struct {
	mu      sync.Mutex
	saved   []model.IndexData
	saveErr error
}

func (m *mockSaver) SaveIndexPrice(ctx context.Context, data model.IndexData) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.saved = append(m.saved, data)
	return nil
}

func (m *mockSaver) getSaved() []model.IndexData {
	m.mu.Lock()
	defer m.mu.Unlock()
	res := make([]model.IndexData, len(m.saved))
	copy(res, m.saved)
	return res
}

func TestPoller_Run(t *testing.T) {
	t.Run("collects and saves all tickers on start and stops on context cancel", func(t *testing.T) {
		fetcher := &mockFetcher{
			prices: map[string]float64{
				"btc_usd": 95000.5,
				"eth_usd": 3400.25,
			},
		}
		saver := &mockSaver{}

		cfg := config.Config{
			Deribit: config.DeribitConfig{
				Tickers:      []string{"btc_usd", "eth_usd"},
				PollInterval: 50 * time.Millisecond,
			},
		}

		p := poller.New(cfg, fetcher, saver)

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})

		go func() {
			p.Run(ctx)
			close(done)
		}()

		// Ждем немного, чтобы прошел стартовый сбор и хотя бы 1 тик таймера
		time.Sleep(80 * time.Millisecond)
		cancel()

		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("poller did not stop after context cancellation")
		}

		saved := saver.getSaved()
		if len(saved) < 2 {
			t.Fatalf("expected at least 2 saved records, got %d", len(saved))
		}

		foundTickers := make(map[string]float64)
		for _, item := range saved {
			if item.Timestamp <= 0 {
				t.Errorf("expected positive unix timestamp, got %d", item.Timestamp)
			}
			foundTickers[item.Ticker] = item.Price
		}

		if foundTickers["btc_usd"] != 95000.5 {
			t.Errorf("expected btc_usd price 95000.5, got %f", foundTickers["btc_usd"])
		}
		if foundTickers["eth_usd"] != 3400.25 {
			t.Errorf("expected eth_usd price 3400.25, got %f", foundTickers["eth_usd"])
		}
	})

	t.Run("continues saving other tickers if one fetch fails", func(t *testing.T) {
		fetcher := &mockFetcher{
			prices: map[string]float64{
				"eth_usd": 3400.25,
			},
			errs: map[string]error{
				"btc_usd": errors.New("deribit timeout"),
			},
		}
		saver := &mockSaver{}

		cfg := config.Config{
			Deribit: config.DeribitConfig{
				Tickers:      []string{"btc_usd", "eth_usd"},
				PollInterval: time.Hour, // длинный интервал, сработает только стартовый сбор
			},
		}

		p := poller.New(cfg, fetcher, saver)

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})

		go func() {
			p.Run(ctx)
			close(done)
		}()

		// Даем стартовому сбору завершиться и отменяем контекст
		time.Sleep(30 * time.Millisecond)
		cancel()
		<-done

		saved := saver.getSaved()
		if len(saved) != 1 {
			t.Fatalf("expected 1 saved record, got %d", len(saved))
		}
		if saved[0].Ticker != "eth_usd" || saved[0].Price != 3400.25 {
			t.Errorf("unexpected saved record: %+v", saved[0])
		}
	})
}
