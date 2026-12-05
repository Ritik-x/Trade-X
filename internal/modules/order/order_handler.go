package order

import (
	"net/http"

	"tradex/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type OrderHandler struct {
	service *OrderService
}

func NewOrderHandler(service *OrderService) *OrderHandler {
	return &OrderHandler{
		service: service,
	}
}

// PlaceOrder places a new paper trading order.
// @Summary Place an order
// @Description Places a buy or sell order for the authenticated user.
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body PlaceOrderRequest true "Order details"
// @Param Idempotency-Key header string false "Unique key to prevent duplicate order submissions"
// @Success 201 {object} OrderAPIResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /orders [post]
func (h *OrderHandler) PlaceOrder(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	var req PlaceOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	req.IdempotencyKey = c.GetHeader("Idempotency-Key")

	order, err := h.service.PlaceOrder(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "order placed successfully",
		"data":    order,
	})
}

// ExecuteOrder executes a pending paper trading order.
// @Summary Execute an order
// @Description Executes the specified order using the latest available market price.
// @Tags Orders
// @Produce json
// @Security BearerAuth
// @Param id path string true "Order ID"
// @Success 200 {object} OrderAPIResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /orders/{id}/execute [post]
func (h *OrderHandler) ExecuteOrder(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid order ID",
		})
		return
	}

	order, err := h.service.ExecuteOrder(
		c.Request.Context(),
		userID,
		orderID,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "order executed successfully",
		"data":    order,
	})
}

// GetPaperAccount returns the user's paper trading account.
// @Summary Get paper trading account
// @Description Returns the authenticated user's paper trading account and cash balance.
// @Tags Paper Trading
// @Produce json
// @Security BearerAuth
// @Success 200 {object} PaperAccountAPIResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /paper-trading/account [get]
func (h *OrderHandler) GetPaperAccount(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	account, err := h.service.GetPaperAccount(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not retrieve paper trading account",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": account,
	})
}

// GetPortfolio returns the user's paper trading positions.
// @Summary Get paper trading portfolio
// @Description Returns all stock positions held in the authenticated user's paper trading account.
// @Tags Paper Trading
// @Produce json
// @Security BearerAuth
// @Success 200 {object} PaperPortfolioAPIResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /paper-trading/portfolio [get]
func (h *OrderHandler) GetPortfolio(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	positions, err := h.service.GetPortfolio(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not retrieve portfolio",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": positions,
	})
}

// GetOrderHistory returns the user's order history.
// @Summary Get order history
// @Description Returns all orders belonging to the authenticated user.
// @Tags Orders
// @Produce json
// @Security BearerAuth
// @Success 200 {object} OrderListAPIResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /orders [get]
func (h *OrderHandler) GetOrderHistory(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	orders, err := h.service.GetOrderHistory(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not retrieve order history",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": orders,
	})
}

// CancelOrder cancels a paper trading order.
// @Summary Cancel an order
// @Description Cancels the specified order for the authenticated user.
// @Tags Orders
// @Produce json
// @Security BearerAuth
// @Param id path string true "Order ID"
// @Success 200 {object} MessageOrderAPIResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /orders/{id}/cancel [post]
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid order ID",
		})
		return
	}

	order, err := h.service.CancelOrder(
		c.Request.Context(),
		userID,
		orderID,
	)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "order cancelled successfully",
		"data":    order,
	})
}
