package auction

import (
	"context"
	"errors"

	"github.com/YarKhan02/Auction/internal/api/dto"
	"github.com/google/uuid"
)

var (
	ErrInvalidBidAmount = errors.New("invalid bid amount")
	ErrAuctionNotActive = errors.New("auction not active")
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) InsertItem(ctx context.Context, item *Item) error {
	return s.repo.InsertItem(ctx, item)
}

func (s *Service) GetItem(ctx context.Context, id uuid.UUID) (*Item, error) {
	return s.repo.GetItem(ctx, id)
}

func (s *Service) PlaceBid(ctx context.Context, req dto.PlaceBidRequest) error {
	if req.BidAmount <= 0{
		return ErrInvalidBidAmount
	}

	status, err := s.repo.AuctionStatus(ctx, req.AuctionID)
	if err != nil {
		return err
	}

	if status != "active" {
		return ErrAuctionNotActive
	}
	
	return nil
}