package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	
	"github.com/YarKhan02/Auction/internal/domain/auction"
	"github.com/google/uuid"
)

//go:embed sql/insert_item.sql
var insertItemSQL string

//go:embed sql/get_item.sql
var getItemSQL string

//go:embed sql/auction_status.sql
var getAuctionStatusSQL string

type AuctionRepository struct {
	db *sql.DB
}

func NewAuctionRepository(db *sql.DB) *AuctionRepository {
	return &AuctionRepository{
		db: db,
	}
}

func (r *AuctionRepository) InsertItem(ctx context.Context, item *auction.Item) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}

	item.ID = id

	_, err = r.db.ExecContext(ctx, insertItemSQL,
		item.ID,
		item.SellerID,
		item.Title,
		item.Description,
		item.StartingPrice,
		item.CurrentPrice,
		item.StartsAt,
		item.EndsAt,
	)
	
	if err != nil {
		return err
	}

	return nil
}

func (r *AuctionRepository) GetItem(ctx context.Context, id uuid.UUID) (*auction.Item, error) {
	var item auction.Item

	err := r.db.QueryRowContext(ctx, getItemSQL, id).Scan(
		&item.ID,
		&item.SellerID,
		&item.Title,
		&item.Description,
		&item.StartingPrice,
		&item.CurrentPrice,
		&item.Status,
		&item.StartsAt,
		&item.EndsAt,
		&item.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *AuctionRepository) AuctionStatus(ctx context.Context, id uuid.UUID) (string, error) {
	var status string

	err := r.db.QueryRowContext(ctx, getAuctionStatusSQL, id).Scan(&status)
	if err != nil {
		return "", err
	}

	return status, nil
}