package entities

import (
	"time"

	"github.com/google/uuid"
)

type OrderType string
type OrderStatus string

const (
	OrderTypeBuy  OrderType = "BUY"
	OrderTypeSell OrderType = "SELL"
)

const (
	OrderStatusPending   OrderStatus = "PENDING"
	OrderStatusPartial   OrderStatus = "PARTIAL"
	OrderStatusCompleted OrderStatus = "COMPLETED"
	OrderStatusCancelled OrderStatus = "CANCELLED"
)

type Order struct {
	ID            string      `json:"id"`
	AccountNumber string      `json:"account_number"`
	Symbol        string      `json:"symbol"`
	OrderType     OrderType   `json:"order_type"`
	Quantity      int64       `json:"quantity"`
	Price         float64     `json:"price"`
	Status        OrderStatus `json:"status"`
	FilledQty     int64       `json:"filled_qty"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

type BuyOrder struct {
	Order
	MarginReserved float64 `json:"margin_reserved"`
}

type SellOrder struct {
	Order
	StockReserved int64 `json:"stock_reserved"`
}

func NewBuyOrder(accountNumber, symbol string, quantity int64, price float64) *BuyOrder {
	return &BuyOrder{
		Order: Order{
			ID:            uuid.New().String(),
			AccountNumber: accountNumber,
			Symbol:        symbol,
			OrderType:     OrderTypeBuy,
			Quantity:      quantity,
			Price:         price,
			Status:        OrderStatusPending,
			FilledQty:     0,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		},
		MarginReserved: quantity * price,
	}
}

func NewSellOrder(accountNumber, symbol string, quantity int64, price float64) *SellOrder {
	return &SellOrder{
		Order: Order{
			ID:            uuid.New().String(),
			AccountNumber: accountNumber,
			Symbol:        symbol,
			OrderType:     OrderTypeSell,
			Quantity:      quantity,
			Price:         price,
			Status:        OrderStatusPending,
			FilledQty:     0,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		},
		StockReserved: quantity,
	}
}

type Execution struct {
	ID        string    `json:"id"`
	OrderID   string    `json:"order_id"`
	Quantity  int64     `json:"quantity"`
	Price     float64   `json:"price"`
	Amount    float64   `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}

func NewExecution(orderID string, quantity int64, price float64) *Execution {
	return &Execution{
		ID:        uuid.New().String(),
		OrderID:   orderID,
		Quantity:  quantity,
		Price:     price,
		Amount:    float64(quantity) * price,
		CreatedAt: time.Now(),
	}
}