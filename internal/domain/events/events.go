package events

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Event interface {
	GetID() string
	GetAggregateID() string
	GetEventType() string
	GetTimestamp() time.Time
	GetVersion() int64
	GetData() json.RawMessage
}

type BaseEvent struct {
	ID          string          `json:"id"`
	AggregateID string          `json:"aggregate_id"`
	EventType   string          `json:"event_type"`
	Timestamp   time.Time       `json:"timestamp"`
	Version     int64           `json:"version"`
	Data        json.RawMessage `json:"data"`
}

func (e BaseEvent) GetID() string {
	return e.ID
}

func (e BaseEvent) GetAggregateID() string {
	return e.AggregateID
}

func (e BaseEvent) GetEventType() string {
	return e.EventType
}

func (e BaseEvent) GetTimestamp() time.Time {
	return e.Timestamp
}

func (e BaseEvent) GetVersion() int64 {
	return e.Version
}

func (e BaseEvent) GetData() json.RawMessage {
	return e.Data
}

func NewBaseEvent(aggregateID, eventType string, version int64, data interface{}) (*BaseEvent, error) {
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	return &BaseEvent{
		ID:          uuid.New().String(),
		AggregateID: aggregateID,
		EventType:   eventType,
		Timestamp:   time.Now(),
		Version:     version,
		Data:        dataBytes,
	}, nil
}

const (
	OrderCreatedEvent    = "OrderCreated"
	OrderCancelledEvent  = "OrderCancelled"
	ExecutionCreatedEvent = "ExecutionCreated"
	MarginReservedEvent  = "MarginReserved"
	MarginReleasedEvent  = "MarginReleased"
	StockReservedEvent   = "StockReserved"
	StockReleasedEvent   = "StockReleased"
	AccountCreatedEvent  = "AccountCreated"
	CashDeductedEvent    = "CashDeducted"
	CashAddedEvent       = "CashAdded"
	StockDeductedEvent   = "StockDeducted"
	StockAddedEvent      = "StockAdded"
)

type OrderCreatedData struct {
	OrderID       string  `json:"order_id"`
	AccountNumber string  `json:"account_number"`
	Symbol        string  `json:"symbol"`
	OrderType     string  `json:"order_type"`
	Quantity      int64   `json:"quantity"`
	Price         float64 `json:"price"`
}

type OrderCancelledData struct {
	OrderID string `json:"order_id"`
	Reason  string `json:"reason"`
}

type ExecutionCreatedData struct {
	ExecutionID string  `json:"execution_id"`
	OrderID     string  `json:"order_id"`
	Quantity    int64   `json:"quantity"`
	Price       float64 `json:"price"`
	Amount      float64 `json:"amount"`
}

type MarginReservedData struct {
	MarginID      string  `json:"margin_id"`
	AccountNumber string  `json:"account_number"`
	OrderID       string  `json:"order_id"`
	Symbol        string  `json:"symbol"`
	Amount        float64 `json:"amount"`
}

type MarginReleasedData struct {
	MarginID      string  `json:"margin_id"`
	AccountNumber string  `json:"account_number"`
	OrderID       string  `json:"order_id"`
	Amount        float64 `json:"amount"`
}

type StockReservedData struct {
	ReservedStockID string `json:"reserved_stock_id"`
	AccountNumber   string `json:"account_number"`
	OrderID         string `json:"order_id"`
	Symbol          string `json:"symbol"`
	Quantity        int64  `json:"quantity"`
}

type StockReleasedData struct {
	ReservedStockID string `json:"reserved_stock_id"`
	AccountNumber   string `json:"account_number"`
	OrderID         string `json:"order_id"`
	Quantity        int64  `json:"quantity"`
}

type AccountCreatedData struct {
	AccountNumber string  `json:"account_number"`
	InitialCash   float64 `json:"initial_cash"`
}

type CashDeductedData struct {
	AccountNumber string  `json:"account_number"`
	Amount        float64 `json:"amount"`
	Reason        string  `json:"reason"`
}

type CashAddedData struct {
	AccountNumber string  `json:"account_number"`
	Amount        float64 `json:"amount"`
	Reason        string  `json:"reason"`
}

type StockDeductedData struct {
	AccountNumber string `json:"account_number"`
	Symbol        string `json:"symbol"`
	Quantity      int64  `json:"quantity"`
	Reason        string `json:"reason"`
}

type StockAddedData struct {
	AccountNumber string `json:"account_number"`
	Symbol        string `json:"symbol"`
	Quantity      int64  `json:"quantity"`
	Reason        string `json:"reason"`
}