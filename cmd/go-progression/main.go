package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sessionforge/internal/go/database"
	"sessionforge/internal/go/events"
	"sessionforge/internal/go/health"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	databaseConfig, err := database.ConfigFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.OpenPostgres(ctx, databaseConfig)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := database.RunMigrations(ctx, db); err != nil {
		log.Fatal(err)
	}

	bus, err := events.NewKafkaBus(events.BrokersFromEnv(), 10*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer bus.Close()
	go func() {
		if err := health.ServeWithMetrics(ctx, envOrDefault("PROGRESSION_HTTP_ADDR", ":8084"), bus.Metrics()); err != nil && ctx.Err() == nil {
			log.Printf("progression health server stopped: %v", err)
		}
	}()
	log.Printf("SessionForge progression consumer listening on %s", events.DungeonResultsTopic)
	if err := events.RunResultConsumer(ctx, db, bus, events.ResultConsumerGroup); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
