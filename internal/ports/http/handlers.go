package http

import (
	"eventsourcing-ledger/internal/application/services"
	"eventsourcing-ledger/internal/domain/entities"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type HTTPHandlers struct {
	orderService   *services.OrderService
	accountService *services.AccountService
	logger         *zap.Logger
}

func NewHTTPHandlers(orderService *services.OrderService, accountService *services.AccountService, logger *zap.Logger) *HTTPHandlers {
	return &HTTPHandlers{
		orderService:   orderService,
		accountService: accountService,
		logger:         logger,
	}
}

type CreateAccountRequest struct {
	AccountNumber string  `json:"account_number" binding:"required"`
	InitialCash   float64 `json:"initial_cash" binding:"required,min=0"`
}

type CreateAccountResponse struct {
	Account *entities.Account `json:"account"`
	Message string            `json:"message"`
}

func (h *HTTPHandlers) CreateAccount(c *gin.Context) {
	var req CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account, err := h.accountService.CreateAccount(c.Request.Context(), req.AccountNumber, req.InitialCash)
	if err != nil {
		h.logger.Error("Failed to create account", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, CreateAccountResponse{
		Account: account,
		Message: "Account created successfully",
	})
}

func (h *HTTPHandlers) GetAccount(c *gin.Context) {
	accountNumber := c.Param("accountNumber")

	account, err := h.accountService.GetAccount(c.Request.Context(), accountNumber)
	if err != nil {
		h.logger.Error("Failed to get account", zap.String("accountNumber", accountNumber), zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"account": account})
}

type CreateOrderRequest struct {
	AccountNumber string  `json:"account_number" binding:"required"`
	Symbol        string  `json:"symbol" binding:"required"`
	OrderType     string  `json:"order_type" binding:"required,oneof=BUY SELL"`
	Quantity      int64   `json:"quantity" binding:"required,min=1"`
	Price         float64 `json:"price" binding:"required,min=0"`
}

type CreateOrderResponse struct {
	Order   *entities.Order `json:"order"`
	Message string          `json:"message"`
}

func (h *HTTPHandlers) CreateOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderType := entities.OrderType(req.OrderType)
	order, err := h.orderService.CreateOrder(c.Request.Context(), req.AccountNumber, req.Symbol, orderType, req.Quantity, req.Price)
	if err != nil {
		h.logger.Error("Failed to create order", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, CreateOrderResponse{
		Order:   order,
		Message: "Order created successfully",
	})
}

func (h *HTTPHandlers) GetOrder(c *gin.Context) {
	orderID := c.Param("orderID")

	order, executions, err := h.orderService.GetOrder(c.Request.Context(), orderID)
	if err != nil {
		h.logger.Error("Failed to get order", zap.String("orderID", orderID), zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order":      order,
		"executions": executions,
	})
}

type CancelOrderRequest struct {
	Reason string `json:"reason" binding:"required"`
}

func (h *HTTPHandlers) CancelOrder(c *gin.Context) {
	orderID := c.Param("orderID")
	
	var req CancelOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.orderService.CancelOrder(c.Request.Context(), orderID, req.Reason)
	if err != nil {
		h.logger.Error("Failed to cancel order", zap.String("orderID", orderID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order cancelled successfully"})
}

type ExecuteOrderRequest struct {
	Quantity int64   `json:"quantity" binding:"required,min=1"`
	Price    float64 `json:"price" binding:"required,min=0"`
}

func (h *HTTPHandlers) ExecuteOrder(c *gin.Context) {
	orderID := c.Param("orderID")
	
	var req ExecuteOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.orderService.ExecuteOrder(c.Request.Context(), orderID, req.Quantity, req.Price)
	if err != nil {
		h.logger.Error("Failed to execute order", zap.String("orderID", orderID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order executed successfully"})
}

type AddCashRequest struct {
	Amount float64 `json:"amount" binding:"required,min=0"`
	Reason string  `json:"reason" binding:"required"`
}

func (h *HTTPHandlers) AddCash(c *gin.Context) {
	accountNumber := c.Param("accountNumber")
	
	var req AddCashRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.accountService.AddCash(c.Request.Context(), accountNumber, req.Amount, req.Reason)
	if err != nil {
		h.logger.Error("Failed to add cash", zap.String("accountNumber", accountNumber), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cash added successfully"})
}

type AddStockRequest struct {
	Symbol   string `json:"symbol" binding:"required"`
	Quantity int64  `json:"quantity" binding:"required,min=1"`
	Reason   string `json:"reason" binding:"required"`
}

func (h *HTTPHandlers) AddStock(c *gin.Context) {
	accountNumber := c.Param("accountNumber")
	
	var req AddStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.accountService.AddStock(c.Request.Context(), accountNumber, req.Symbol, req.Quantity, req.Reason)
	if err != nil {
		h.logger.Error("Failed to add stock", zap.String("accountNumber", accountNumber), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Stock added successfully"})
}

func (h *HTTPHandlers) SetupRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	
	accounts := api.Group("/accounts")
	{
		accounts.POST("", h.CreateAccount)
		accounts.GET("/:accountNumber", h.GetAccount)
		accounts.POST("/:accountNumber/cash", h.AddCash)
		accounts.POST("/:accountNumber/stock", h.AddStock)
	}
	
	orders := api.Group("/orders")
	{
		orders.POST("", h.CreateOrder)
		orders.GET("/:orderID", h.GetOrder)
		orders.POST("/:orderID/cancel", h.CancelOrder)
		orders.POST("/:orderID/execute", h.ExecuteOrder)
	}
}