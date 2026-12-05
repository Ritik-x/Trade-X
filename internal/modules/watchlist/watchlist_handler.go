package watchlist

import (
	"net/http"

	"tradex/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *WatchlistService
}

func NewHandler(service *WatchlistService) *Handler {
	return &Handler{
		service: service,
	}
}

type CreateWatchlistRequest struct {
	Name string `json:"name" binding:"required" example:"My Watchlist"`
}

type AddStockRequest struct {
	InstrumentID uuid.UUID `json:"instrument_id" binding:"required"`
}

// POST /api/v1/watchlists

// Create creates a new watchlist.
// @Summary Create watchlist
// @Description Creates a watchlist for the authenticated user.
// @Tags Watchlists
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateWatchlistRequest true "Watchlist details"
// @Success 201 {object} CreateWatchlistAPIResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /watchlists [post]
func (h *Handler) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	var req CreateWatchlistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "watchlist name is required",
		})
		return
	}

	watchlist, err := h.service.Create(
		c.Request.Context(),
		userID,
		req.Name,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "watchlist created successfully",
		"data":    watchlist,
	})
}

// GET /api/v1/watchlists

// GetAll returns all watchlists belonging to the authenticated user.
// @Summary Get all watchlists
// @Description Returns all watchlists created by the authenticated user.
// @Tags Watchlists
// @Produce json
// @Security BearerAuth
// @Success 200 {object} WatchlistListAPIResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /watchlists [get]
func (h *Handler) GetAll(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	watchlists, err := h.service.GetByUserID(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not retrieve watchlists",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": watchlists,
	})
}

// POST /api/v1/watchlists/:id/stocks

// AddStock adds a stock to a watchlist.
// @Summary Add stock to watchlist
// @Description Adds an instrument to the specified watchlist.
// @Tags Watchlists
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Watchlist ID" example(550e8400-e29b-41d4-a716-446655440000)
// @Param request body AddStockRequest true "Instrument details"
// @Success 200 {object} MessageAPIResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /watchlists/{id}/stocks [post]
func (h *Handler) AddStock(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	watchlistID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid watchlist ID",
		})
		return
	}

	var req AddStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "valid instrument_id is required",
		})
		return
	}

	err = h.service.AddStock(
		c.Request.Context(),
		userID,
		watchlistID,
		req.InstrumentID,
	)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "stock added to watchlist successfully",
	})
}

// DELETE /api/v1/watchlists/:id/stocks/:instrument_id

// RemoveStock removes a stock from a watchlist.
// @Summary Remove stock from watchlist
// @Description Removes the specified instrument from the watchlist.
// @Tags Watchlists
// @Produce json
// @Security BearerAuth
// @Param id path string true "Watchlist ID" example(550e8400-e29b-41d4-a716-446655440000)
// @Param instrument_id path string true "Instrument ID" example(550e8400-e29b-41d4-a716-446655440001)
// @Success 200 {object} MessageAPIResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /watchlists/{id}/stocks/{instrument_id} [delete]
func (h *Handler) RemoveStock(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	watchlistID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid watchlist ID",
		})
		return
	}

	instrumentID, err := uuid.Parse(c.Param("instrument_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid instrument ID",
		})
		return
	}

	err = h.service.RemoveStock(
		c.Request.Context(),
		userID,
		watchlistID,
		instrumentID,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "stock removed from watchlist successfully",
	})
}

// GET /api/v1/watchlists/:id/stocks

// GetStocks returns all stocks in a watchlist.
// @Summary Get watchlist stocks
// @Description Returns stocks and their latest available market data for a watchlist.
// @Tags Watchlists
// @Produce json
// @Security BearerAuth
// @Param id path string true "Watchlist ID" example(550e8400-e29b-41d4-a716-446655440000)
// @Success 200 {object} WatchlistStocksAPIResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /watchlists/{id}/stocks [get]
func (h *Handler) GetStocks(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	watchlistID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid watchlist ID",
		})
		return
	}

	stocks, err := h.service.GetWatchlistStocks(
		c.Request.Context(),
		userID,
		watchlistID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not retrieve watchlist stocks",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": stocks,
	})
}
