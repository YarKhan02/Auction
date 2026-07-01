package postgres

import (
	"context"
	"database/sql"
	_ "embed"
)

//go:embed sql/activate_schedule.sql
var activateScheduleSQL string

//go:embed sql/end_expired.sql
var endExpiredSQL string

type AuctionSchedulerRepository struct {
	db *sql.DB
}

func NewAuctionSchedulerRepository(db *sql.DB) *AuctionSchedulerRepository {
	return &AuctionSchedulerRepository{
		db: db,
	}
}

func (r *AuctionSchedulerRepository) ActivateScheduledAuctions(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, activateScheduleSQL)
	return err
}

func (r *AuctionSchedulerRepository) EndExpiredAuctions(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, endExpiredSQL)
	return err
}