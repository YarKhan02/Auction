package auction

import (
	"time"

	"github.com/google/uuid"
)

type Item struct {
	ID 					uuid.UUID
	SellerID 			uuid.UUID
	Title 				string
	Description 		string
	StartingPrice 		float64
	CurrentPrice 		float64
	CurrentWinnerID 	uuid.UUID
	Status 				string
	StartsAt 			time.Time
	EndsAt 				time.Time
	CreatedAt 			time.Time
	UpdatedAt 			time.Time
}