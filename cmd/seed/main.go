package main

import (
	"context"
	"log"

	"pqc-platform/internal/app"
	"pqc-platform/internal/config"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	application, err := app.New(ctx, cfg)
	if err != nil {
		log.Fatalf("bootstrap failed: %v", err)
	}
	defer func() {
		if err := application.Shutdown(context.Background()); err != nil {
			log.Printf("shutdown error: %v", err)
		}
	}()

	if err := application.Simulator.Seed(ctx); err != nil {
		log.Fatalf("seed failed: %v", err)
	}

	log.Printf("seed complete")
}
