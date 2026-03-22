package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"pqc-platform/internal/app"
	"pqc-platform/internal/config"
)

func main() {
	cfg := config.Load()
	cfg.SimulationMode = true

	ctx := context.Background()
	application, err := app.New(ctx, cfg)
	if err != nil {
		log.Fatalf("bootstrap failed: %v", err)
	}

	go func() {
		if err := application.Simulator.Start(context.Background()); err != nil {
			log.Fatalf("simulation failed: %v", err)
		}
	}()

	log.Printf("simulation started with %d nodes and tick %s", cfg.SimulationNodes, cfg.SimulationTick)

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)
	<-shutdown

	if err := application.Shutdown(context.Background()); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Printf("simulation shutdown complete")
}
