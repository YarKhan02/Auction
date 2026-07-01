package dto

import "time"

type ErrorResponse struct {
	Error string `json:"error"`
}

type ItemResponse struct {
	ID          	string  	`json:"id"`
	SellerID    	string  	`json:"seller_id"`
	Title       	string  	`json:"title"`
	Description 	string  	`json:"description"`
	StartingPrice 	float64 	`json:"starting_price"`
	CurrentPrice  	float64 	`json:"current_price"`
	Status	  		string  	`json:"status"`
	StartsAt    	time.Time  	`json:"starts_at"`
	EndsAt      	time.Time  	`json:"ends_at"`
	CreatedAt   	time.Time  	`json:"created_at"`
}