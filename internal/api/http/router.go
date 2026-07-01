package http

import (
	"github.com/YarKhan02/Auction/internal/config"
	"github.com/YarKhan02/Auction/internal/api/http/handler"
	"github.com/YarKhan02/Auction/internal/domain/auction"

	"github.com/gin-gonic/gin"
)

func Router(cfg *config.Config, auctionSvc *auction.Service) *gin.Engine {
	r := gin.Default()

	auctionHandler := handler.NewAuctionHandler(auctionSvc)

	auction := r.Group("/auction")
	{
		auction.POST("/", auctionHandler.InsertItem)
		auction.GET("/:id", auctionHandler.GetItem)
		auction.POST("/bid", auctionHandler.PlaceBid)
	}
	
	return r
}