package entities

import (
	"time"

	"github.com/google/uuid"
)

type Account struct {
	AccountNumber string              `json:"account_number"`
	CashBalance   float64             `json:"cash_balance"`
	Holdings      map[string]int64    `json:"holdings"`
	Margins       map[string]float64  `json:"margins"`
	ReservedStock map[string]int64    `json:"reserved_stock"`
	CreatedAt     time.Time           `json:"created_at"`
	UpdatedAt     time.Time           `json:"updated_at"`
}

func NewAccount(accountNumber string, initialCash float64) *Account {
	return &Account{
		AccountNumber: accountNumber,
		CashBalance:   initialCash,
		Holdings:      make(map[string]int64),
		Margins:       make(map[string]float64),
		ReservedStock: make(map[string]int64),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
}

type Margin struct {
	ID            string    `json:"id"`
	AccountNumber string    `json:"account_number"`
	OrderID       string    `json:"order_id"`
	Symbol        string    `json:"symbol"`
	Amount        float64   `json:"amount"`
	CreatedAt     time.Time `json:"created_at"`
}

func NewMargin(accountNumber, orderID, symbol string, amount float64) *Margin {
	return &Margin{
		ID:            uuid.New().String(),
		AccountNumber: accountNumber,
		OrderID:       orderID,
		Symbol:        symbol,
		Amount:        amount,
		CreatedAt:     time.Now(),
	}
}

type ReservedStock struct {
	ID            string    `json:"id"`
	AccountNumber string    `json:"account_number"`
	OrderID       string    `json:"order_id"`
	Symbol        string    `json:"symbol"`
	Quantity      int64     `json:"quantity"`
	CreatedAt     time.Time `json:"created_at"`
}

func NewReservedStock(accountNumber, orderID, symbol string, quantity int64) *ReservedStock {
	return &ReservedStock{
		ID:            uuid.New().String(),
		AccountNumber: accountNumber,
		OrderID:       orderID,
		Symbol:        symbol,
		Quantity:      quantity,
		CreatedAt:     time.Now(),
	}
}