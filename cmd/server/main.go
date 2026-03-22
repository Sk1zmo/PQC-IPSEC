package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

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

	if cfg.SimulationMode {
		go func() {
			if err := application.Simulator.Start(context.Background()); err != nil {
				log.Printf("simulator stopped: %v", err)
			}
		}()
	}

	go func() {
		log.Printf("server listening on %s", cfg.Address())
		if err := application.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)
	<-shutdown

	if err := application.Shutdown(context.Background()); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Printf("shutdown complete")
}
