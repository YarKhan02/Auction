package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/YarKhan02/Auction/internal/config"
	"github.com/YarKhan02/Auction/internal/infrastructure/postgres"
	"github.com/YarKhan02/Auction/internal/infrastructure/scheduler"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("database ping failed: %v", err)
	}

	auctionSchedulerRepo := postgres.NewAuctionSchedulerRepository(db)
	auctionScheduler := scheduler.NewAuctionScheduler(auctionSchedulerRepo)
	
	go auctionScheduler.StartAuctionScheduler()

	select {}
}