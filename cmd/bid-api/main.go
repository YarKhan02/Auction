package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"
	"errors"

	apihttp "github.com/YarKhan02/Auction/internal/api/http"
	"github.com/YarKhan02/Auction/internal/config"
	"github.com/YarKhan02/Auction/internal/domain/auction"
	"github.com/YarKhan02/Auction/internal/infrastructure/postgres"
	"github.com/YarKhan02/Auction/internal/infrastructure/postgres/migration"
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

	if err := migration.RunMigration(cfg.MigrationsPath, cfg.DatabaseURL); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	auctionRepo := postgres.NewAuctionRepository(db)

	auctionService := auction.NewService(auctionRepo)

	router := apihttp.Router(cfg, auctionService)

	if err := router.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}