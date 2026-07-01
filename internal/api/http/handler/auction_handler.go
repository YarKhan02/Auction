package handler

import (
	"net/http"

	"github.com/YarKhan02/Auction/internal/api/dto"
	"github.com/YarKhan02/Auction/internal/domain/auction"
	"github.com/google/uuid"

	"github.com/gin-gonic/gin"
)

type AuctionHandler struct {
	auctionSvc *auction.Service
}

func NewAuctionHandler(auctionSvc *auction.Service) *AuctionHandler {
	return &AuctionHandler{
		auctionSvc: auctionSvc,
	}
}

func (h *AuctionHandler) InsertItem(c *gin.Context) {
	var req dto.InsertItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	item := &auction.Item{
		SellerID: req.SellerID,
		Title: req.Title,
		Description: req.Description,
		StartingPrice: req.StartingPrice,
		CurrentPrice: req.CurrentPrice,
		StartsAt: req.StartsAt,
		EndsAt: req.EndsAt,
	}

	err := h.auctionSvc.InsertItem(c.Request.Context(), item)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "failed to insert item")
		return
	}

	writeJSON(c, http.StatusCreated, item)
}

func (h *AuctionHandler) GetItem(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid uuid")
		return
	}
	
	item, err := h.auctionSvc.GetItem(c.Request.Context(), id)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "failed to get item")
		return
	}

	res := dto.ItemResponse{
		ID: item.ID.String(),
		SellerID: item.SellerID.String(),
		Title: item.Title,
		Description: item.Description,
		StartingPrice: item.StartingPrice,
		CurrentPrice: item.CurrentPrice,
		Status: item.Status,
		StartsAt: item.StartsAt,
		EndsAt: item.EndsAt,
		CreatedAt: item.CreatedAt,
	}

	writeJSON(c, http.StatusOK, res)
}

func (h *AuctionHandler) PlaceBid(c *gin.Context) {
	var req dto.PlaceBidRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request payload")
		return
	}

	err := h.auctionSvc.PlaceBid(c.Request.Context(), req)

	if err != nil {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(c, http.StatusOK, "pending")
}