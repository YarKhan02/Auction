package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/YarKhan02/Auction/internal/infrastructure/postgres"
)

type AuctionScheduler struct {
	repo *postgres.AuctionSchedulerRepository
}

func NewAuctionScheduler(repo *postgres.AuctionSchedulerRepository) *AuctionScheduler {
	return &AuctionScheduler{
		repo: repo,
	}
}

func (s *AuctionScheduler) StartAuctionScheduler() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C{
		ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)

		if err := s.repo.ActivateScheduledAuctions(ctx); err != nil {
			log.Println("activate error: ", err)
		}

		if err := s.repo.EndExpiredAuctions(ctx); err != nil {
			log.Println("end error: ", err)
		}

		cancel()
	}
}