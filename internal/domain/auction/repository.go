package auction

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	InsertItem(ctx context.Context, item *Item) error
	GetItem(ctx context.Context, id uuid.UUID) (*Item, error)
	AuctionStatus(ctx context.Context, id uuid.UUID) (string, error)
}