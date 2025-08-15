package handlers

import (
	"context"
	"encoding/json"
	"eventsourcing-ledger/internal/application/services"
	"eventsourcing-ledger/internal/domain/entities"
	"eventsourcing-ledger/internal/domain/events"
	"eventsourcing-ledger/internal/infrastructure/eventbus"
	"fmt"

	"go.uber.org/zap"
)

type TradingHandler struct {
	accountService *services.AccountService
	logger         *zap.Logger
}

func NewTradingHandler(accountService *services.AccountService, logger *zap.Logger) *TradingHandler {
	return &TradingHandler{
		accountService: accountService,
		logger:         logger,
	}
}

func (h *TradingHandler) Handle(ctx context.Context, event events.Event) error {
	switch event.GetEventType() {
	case events.OrderCreatedEvent:
		return h.handleOrderCreated(ctx, event)
	case events.OrderCancelledEvent:
		return h.handleOrderCancelled(ctx, event)
	case events.ExecutionCreatedEvent:
		return h.handleExecutionCreated(ctx, event)
	default:
		h.logger.Debug("Unhandled event type", zap.String("eventType", event.GetEventType()))
		return nil
	}
}

func (h *TradingHandler) GetEventTypes() []string {
	return []string{
		events.OrderCreatedEvent,
		events.OrderCancelledEvent,
		events.ExecutionCreatedEvent,
	}
}

func (h *TradingHandler) handleOrderCreated(ctx context.Context, event events.Event) error {
	var data events.OrderCreatedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return fmt.Errorf("failed to unmarshal order created data: %w", err)
	}

	orderType := entities.OrderType(data.OrderType)
	
	if orderType == entities.OrderTypeBuy {
		amount := float64(data.Quantity) * data.Price
		err := h.accountService.ReserveMargin(ctx, data.AccountNumber, data.OrderID, data.Symbol, amount)
		if err != nil {
			h.logger.Error("Failed to reserve margin for buy order",
				zap.String("orderID", data.OrderID),
				zap.String("accountNumber", data.AccountNumber),
				zap.Error(err))
			return fmt.Errorf("failed to reserve margin for buy order %s: %w", data.OrderID, err)
		}
		
		h.logger.Info("Margin reserved for buy order",
			zap.String("orderID", data.OrderID),
			zap.String("accountNumber", data.AccountNumber),
			zap.Float64("amount", amount))
			
	} else if orderType == entities.OrderTypeSell {
		err := h.accountService.ReserveStock(ctx, data.AccountNumber, data.OrderID, data.Symbol, data.Quantity)
		if err != nil {
			h.logger.Error("Failed to reserve stock for sell order",
				zap.String("orderID", data.OrderID),
				zap.String("accountNumber", data.AccountNumber),
				zap.Error(err))
			return fmt.Errorf("failed to reserve stock for sell order %s: %w", data.OrderID, err)
		}
		
		h.logger.Info("Stock reserved for sell order",
			zap.String("orderID", data.OrderID),
			zap.String("accountNumber", data.AccountNumber),
			zap.Int64("quantity", data.Quantity))
	}

	return nil
}

func (h *TradingHandler) handleOrderCancelled(ctx context.Context, event events.Event) error {
	var data events.OrderCancelledData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return fmt.Errorf("failed to unmarshal order cancelled data: %w", err)
	}

	aggregateID := event.GetAggregateID()
	account, err := h.getAccountForOrder(ctx, aggregateID)
	if err != nil {
		return fmt.Errorf("failed to get account for order %s: %w", data.OrderID, err)
	}

	err = h.accountService.ReleaseMargin(ctx, account.AccountNumber, data.OrderID)
	if err != nil {
		h.logger.Debug("No margin to release for cancelled order", 
			zap.String("orderID", data.OrderID),
			zap.String("accountNumber", account.AccountNumber))
	} else {
		h.logger.Info("Margin released for cancelled order",
			zap.String("orderID", data.OrderID),
			zap.String("accountNumber", account.AccountNumber))
	}

	err = h.accountService.ReleaseStock(ctx, account.AccountNumber, data.OrderID)
	if err != nil {
		h.logger.Debug("No stock to release for cancelled order", 
			zap.String("orderID", data.OrderID),
			zap.String("accountNumber", account.AccountNumber))
	} else {
		h.logger.Info("Stock released for cancelled order",
			zap.String("orderID", data.OrderID),
			zap.String("accountNumber", account.AccountNumber))
	}

	return nil
}

func (h *TradingHandler) handleExecutionCreated(ctx context.Context, event events.Event) error {
	var data events.ExecutionCreatedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return fmt.Errorf("failed to unmarshal execution created data: %w", err)
	}

	aggregateID := event.GetAggregateID()
	account, err := h.getAccountForOrder(ctx, aggregateID)
	if err != nil {
		return fmt.Errorf("failed to get account for order %s: %w", data.OrderID, err)
	}

	h.logger.Info("Execution created",
		zap.String("executionID", data.ExecutionID),
		zap.String("orderID", data.OrderID),
		zap.String("accountNumber", account.AccountNumber),
		zap.Int64("quantity", data.Quantity),
		zap.Float64("price", data.Price),
		zap.Float64("amount", data.Amount))

	return nil
}

func (h *TradingHandler) getAccountForOrder(ctx context.Context, orderID string) (*entities.Account, error) {
	return nil, fmt.Errorf("account lookup not implemented for order %s", orderID)
}

var _ eventbus.EventHandler = (*TradingHandler)(nil)