package dto

import (
	"time"

	"github.com/google/uuid"
)


type InsertItemRequest struct {
	SellerID 			uuid.UUID		`json:"seller_id" binding:"required"`
	Title 				string			`json:"title" binding:"required"`
	Description 		string			`json:"description" binding:"required"`
	StartingPrice 		float64			`json:"starting_price" binding:"required"`
	CurrentPrice 		float64			`json:"current_price" binding:"required"`
	StartsAt 			time.Time		`json:"starts_at" binding:"required"`
	EndsAt 				time.Time		`json:"ends_at" binding:"required"`
}

type PlaceBidRequest struct {
	AuctionID 			uuid.UUID		`json:"auction_id" binding:"required"`
	BidderID 			uuid.UUID		`json:"bidder_id" binding:"required"`
	BidAmount 			float64			`json:"bid_amount" binding:"required"`
}