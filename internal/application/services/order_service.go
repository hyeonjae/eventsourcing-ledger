package services

import (
	"context"
	"eventsourcing-ledger/internal/domain/aggregates"
	"eventsourcing-ledger/internal/domain/entities"
	"eventsourcing-ledger/internal/infrastructure/eventbus"
	"eventsourcing-ledger/internal/infrastructure/eventstore"
	"fmt"

	"go.uber.org/zap"
)

type OrderService struct {
	eventStore eventstore.EventStore
	eventBus   eventbus.EventBus
	logger     *zap.Logger
}

func NewOrderService(eventStore eventstore.EventStore, eventBus eventbus.EventBus, logger *zap.Logger) *OrderService {
	return &OrderService{
		eventStore: eventStore,
		eventBus:   eventBus,
		logger:     logger,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, accountNumber, symbol string, orderType entities.OrderType, quantity int64, price float64) (*entities.Order, error) {
	orderAggregate := aggregates.NewOrderAggregate("")
	
	err := orderAggregate.CreateOrder(accountNumber, symbol, orderType, quantity, price)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	err = s.eventStore.AppendEvents(ctx, orderAggregate.GetID(), 0, orderAggregate.GetUncommittedEvents())
	if err != nil {
		return nil, fmt.Errorf("failed to store order events: %w", err)
	}

	err = s.eventBus.Publish(ctx, orderAggregate.GetUncommittedEvents()...)
	if err != nil {
		s.logger.Error("Failed to publish order events", zap.Error(err))
	}

	orderAggregate.MarkEventsAsCommitted()
	
	s.logger.Info("Order created successfully", 
		zap.String("orderID", orderAggregate.GetID()),
		zap.String("accountNumber", accountNumber),
		zap.String("symbol", symbol),
		zap.String("type", string(orderType)))

	return orderAggregate.Order, nil
}

func (s *OrderService) CancelOrder(ctx context.Context, orderID, reason string) error {
	events, err := s.eventStore.GetEvents(ctx, orderID, 0)
	if err != nil {
		return fmt.Errorf("failed to load order events: %w", err)
	}

	if len(events) == 0 {
		return fmt.Errorf("order not found: %s", orderID)
	}

	orderAggregate := aggregates.NewOrderAggregate(orderID)
	err = orderAggregate.LoadFromHistory(events)
	if err != nil {
		return fmt.Errorf("failed to rebuild order aggregate: %w", err)
	}

	err = orderAggregate.CancelOrder(reason)
	if err != nil {
		return fmt.Errorf("failed to cancel order: %w", err)
	}

	err = s.eventStore.AppendEvents(ctx, orderAggregate.GetID(), orderAggregate.GetVersion()-1, orderAggregate.GetUncommittedEvents())
	if err != nil {
		return fmt.Errorf("failed to store order cancellation events: %w", err)
	}

	err = s.eventBus.Publish(ctx, orderAggregate.GetUncommittedEvents()...)
	if err != nil {
		s.logger.Error("Failed to publish order cancellation events", zap.Error(err))
	}

	orderAggregate.MarkEventsAsCommitted()
	
	s.logger.Info("Order cancelled successfully", 
		zap.String("orderID", orderID),
		zap.String("reason", reason))

	return nil
}

func (s *OrderService) ExecuteOrder(ctx context.Context, orderID string, quantity int64, price float64) error {
	events, err := s.eventStore.GetEvents(ctx, orderID, 0)
	if err != nil {
		return fmt.Errorf("failed to load order events: %w", err)
	}

	if len(events) == 0 {
		return fmt.Errorf("order not found: %s", orderID)
	}

	orderAggregate := aggregates.NewOrderAggregate(orderID)
	err = orderAggregate.LoadFromHistory(events)
	if err != nil {
		return fmt.Errorf("failed to rebuild order aggregate: %w", err)
	}

	err = orderAggregate.ExecuteOrder(quantity, price)
	if err != nil {
		return fmt.Errorf("failed to execute order: %w", err)
	}

	err = s.eventStore.AppendEvents(ctx, orderAggregate.GetID(), orderAggregate.GetVersion()-1, orderAggregate.GetUncommittedEvents())
	if err != nil {
		return fmt.Errorf("failed to store order execution events: %w", err)
	}

	err = s.eventBus.Publish(ctx, orderAggregate.GetUncommittedEvents()...)
	if err != nil {
		s.logger.Error("Failed to publish order execution events", zap.Error(err))
	}

	orderAggregate.MarkEventsAsCommitted()
	
	s.logger.Info("Order executed successfully", 
		zap.String("orderID", orderID),
		zap.Int64("quantity", quantity),
		zap.Float64("price", price))

	return nil
}

func (s *OrderService) GetOrder(ctx context.Context, orderID string) (*entities.Order, []*entities.Execution, error) {
	events, err := s.eventStore.GetEvents(ctx, orderID, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load order events: %w", err)
	}

	if len(events) == 0 {
		return nil, nil, fmt.Errorf("order not found: %s", orderID)
	}

	orderAggregate := aggregates.NewOrderAggregate(orderID)
	err = orderAggregate.LoadFromHistory(events)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to rebuild order aggregate: %w", err)
	}

	return orderAggregate.Order, orderAggregate.Executions, nil
}