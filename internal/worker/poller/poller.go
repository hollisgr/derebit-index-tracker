package poller

import (
	"context"
	"derebit-index-tracker/internal/config"
	"derebit-index-tracker/internal/model"
	"log"
	"sync"
	"time"
)

type PriceFetcher interface {
	GetIndexPrice(ctx context.Context, ticker string) (float64, error)
}

type PriceSaver interface {
	SaveIndexPrice(ctx context.Context, data model.IndexData) error
}

type Poller struct {
	fetcher  PriceFetcher
	saver    PriceSaver
	tickers  []string
	interval time.Duration
}

func New(cfg config.Config, fetcher PriceFetcher, saver PriceSaver) *Poller {
	return &Poller{
		fetcher:  fetcher,
		saver:    saver,
		tickers:  cfg.Deribit.Tickers,
		interval: cfg.Deribit.PollInterval,
	}
}

func (p *Poller) Run(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	p.collectAll(ctx)

	for {
		select {
		case <-ctx.Done():
			log.Println("Poller stopped")
			return
		case <-ticker.C:
			p.collectAll(ctx)
		}
	}

}

func (p *Poller) collectAll(ctx context.Context) {
	timeStamp := time.Now().UTC().Unix()

	var wg sync.WaitGroup
	for _, t := range p.tickers {
		wg.Add(1)

		go func(ticker string) {
			defer wg.Done()

			price, err := p.fetcher.GetIndexPrice(ctx, ticker)
			if err != nil {
				log.Printf("failed to fecth index: %s: %v", ticker, err)
				return
			}

			data := model.IndexData{
				Ticker:    ticker,
				Price:     price,
				Timestamp: timeStamp,
			}

			err = p.saver.SaveIndexPrice(ctx, data)
			if err != nil {
				log.Printf("failed to save index data: %s: %v", ticker, err)
				return
			}
		}(t)
	}

	wg.Wait()
}
