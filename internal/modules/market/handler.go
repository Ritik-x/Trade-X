package market

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// GetAll returns all available market instruments.
// @Summary Get all stocks
// @Description Returns all available stock instruments.
// @Tags Market
// @Produce json
// @Success 200 {object} InstrumentListAPIResponse
// @Failure 500 {object} ErrorResponse
// @Router /stocks [get]
func (h *Handler) GetAll(c *gin.Context) {
	instruments, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not retrieve instruments",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": instruments,
	})
}

// GetBySymbol returns an instrument by exchange and symbol.
// @Summary Get stock details
// @Description Returns instrument details for the specified exchange and symbol.
// @Tags Market
// @Produce json
// @Param exchange path string true "Stock exchange" example(NSE)
// @Param symbol path string true "Stock symbol" example(RELIANCE)
// @Success 200 {object} InstrumentAPIResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /stocks/{exchange}/{symbol} [get]
func (h *Handler) GetBySymbol(c *gin.Context) {
	exchange := c.Param("exchange")
	symbol := c.Param("symbol")

	instrument, err := h.service.GetBySymbol(
		c.Request.Context(),
		exchange,
		symbol,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "instrument not found",
			})
			return
		}

		if err.Error() == "unsupported exchange" || err.Error() == "symbol is required" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not retrieve instrument",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": instrument,
	})
}

// GetQuote returns the latest stored market quote.
// @Summary Get stock quote
// @Description Returns the latest stored quote for the specified stock.
// @Tags Market
// @Produce json
// @Param exchange path string true "Stock exchange" example(NSE)
// @Param symbol path string true "Stock symbol" example(RELIANCE)
// @Success 200 {object} QuoteAPIResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /stocks/{exchange}/{symbol}/quote [get]
func (h *Handler) GetQuote(c *gin.Context) {
	quote, err := h.service.GetQuote(
		c.Request.Context(),
		c.Param("exchange"),
		c.Param("symbol"),
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "instrument not found",
			})
			return
		}

		if err.Error() == "quote not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "quote not available",
			})
			return
		}

		if err.Error() == "unsupported exchange" || err.Error() == "symbol is required" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not retrieve market quote",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": quote,
	})
}

// RefreshQuote fetches and stores the latest market quote.
// @Summary Refresh stock quote
// @Description Fetches the latest quote from NSE and stores it in the database.
// @Tags Market
// @Produce json
// @Param exchange path string true "Stock exchange" example(NSE)
// @Param symbol path string true "Stock symbol" example(RELIANCE)
// @Success 200 {object} RefreshQuoteAPIResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 502 {object} ErrorResponse
// @Router /stocks/{exchange}/{symbol}/refresh [post]
func (h *Handler) RefreshQuote(c *gin.Context) {
	quote, err := h.service.FetchAndStoreQuote(
		c.Request.Context(),
		c.Param("exchange"),
		c.Param("symbol"),
	)

	if err != nil {
		log.Printf(
			"REFRESH QUOTE ERROR | exchange=%s | symbol=%s | error=%+v",
			c.Param("exchange"),
			c.Param("symbol"),
			err,
		)

		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "instrument not found",
			})
			return
		}

		if err.Error() == "unsupported exchange" ||
			err.Error() == "symbol is required" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusBadGateway, gin.H{
			"error": "could not refresh market quote from NSE",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "market quote refreshed successfully",
		"data":    quote,
	})
}
