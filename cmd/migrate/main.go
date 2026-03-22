package main

import (
	"context"
	"log"

	"pqc-platform/internal/config"
	"pqc-platform/internal/data/db"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := db.NewPostgresPool(ctx, cfg.PostgresURL)
	if err != nil {
		log.Fatalf("postgres connection failed: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, "./migrations"); err != nil {
		log.Fatalf("migrations failed: %v", err)
	}

	log.Printf("migrations complete")
}
