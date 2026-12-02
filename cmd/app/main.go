package main

import (
	"context"
	deribit "derebit-index-tracker/internal/client/derebit"
	"derebit-index-tracker/internal/config"
	"derebit-index-tracker/internal/handler"
	"derebit-index-tracker/internal/service"
	"derebit-index-tracker/internal/storage/postgres"
	"derebit-index-tracker/internal/worker/poller"
	"derebit-index-tracker/pkg/pg"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.MustLoad(".env")
	pool, err := pg.NewPool(ctx, 3, cfg.Postgresql.DSN())
	if err != nil {
		log.Fatalf("pg creating new pool err: %v", err)
	}

	err = pool.Ping(ctx)
	if err != nil {
		log.Fatalf("pg pinging pool err: %v", err)
	}

	defer pool.Close()

	router := gin.Default()

	storage := postgres.New(pool)
	service := service.New(storage)
	handler := handler.New(service)
	indexTracker := deribit.New(cfg.Deribit)
	pricePoller := poller.New(cfg.Deribit, indexTracker, service)

	go pricePoller.Run(ctx)

	handler.RegisterRoutes(router)

	srv := &http.Server{
		Addr:    cfg.Listen.Addr(),
		Handler: router,
	}

	go func() {
		log.Printf("http server strating on %s", cfg.Listen.Addr())
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server err: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down gracefully...")

	shutdownCTX, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = srv.Shutdown(shutdownCTX)
	if err != nil {
		log.Printf("http server shuting down err: %v", err)
	}
}
