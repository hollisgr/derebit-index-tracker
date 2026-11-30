package main

import (
	"context"
	"derebit-index-tracker/internal/config"
	"derebit-index-tracker/internal/handler"
	"derebit-index-tracker/internal/service"
	"derebit-index-tracker/internal/storage/postgres"
	"derebit-index-tracker/pkg/pg"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.MustLoad(".env")
	pool, err := pg.NewPool(context.Background(), 3, cfg.Postgresql.DSN())
	if err != nil {
		log.Fatalf("pg creating new pool err: %v", err)
	}

	err = pool.Ping(context.Background())
	if err != nil {
		log.Fatalf("pg pinging pool err: %v", err)
	}

	router := gin.Default()

	storage := postgres.New(pool)
	service := service.New(storage)
	handler := handler.New(service)

	handler.RegisterRoutes(router)
}
