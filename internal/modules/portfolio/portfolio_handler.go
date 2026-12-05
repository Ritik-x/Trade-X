package portfolio

import (
	"net/http"

	"tradex/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetSummary returns the authenticated user's portfolio summary.
// @Summary Get portfolio summary
// @Description Returns cash balance, portfolio valuation, unrealized P&L, and individual positions.
// @Tags Portfolio
// @Produce json
// @Security BearerAuth
// @Success 200 {object} PortfolioSummaryAPIResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /portfolio [get]
func (h *Handler) GetSummary(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	summary, err := h.service.GetSummary(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": summary,
	})
}
