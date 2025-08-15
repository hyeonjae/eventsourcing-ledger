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

type AccountService struct {
	eventStore eventstore.EventStore
	eventBus   eventbus.EventBus
	logger     *zap.Logger
}

func NewAccountService(eventStore eventstore.EventStore, eventBus eventbus.EventBus, logger *zap.Logger) *AccountService {
	return &AccountService{
		eventStore: eventStore,
		eventBus:   eventBus,
		logger:     logger,
	}
}

func (s *AccountService) CreateAccount(ctx context.Context, accountNumber string, initialCash float64) (*entities.Account, error) {
	accountAggregate := aggregates.NewAccountAggregate(accountNumber)
	
	err := accountAggregate.CreateAccount(accountNumber, initialCash)
	if err != nil {
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	err = s.eventStore.AppendEvents(ctx, accountAggregate.GetID(), 0, accountAggregate.GetUncommittedEvents())
	if err != nil {
		return nil, fmt.Errorf("failed to store account events: %w", err)
	}

	err = s.eventBus.Publish(ctx, accountAggregate.GetUncommittedEvents()...)
	if err != nil {
		s.logger.Error("Failed to publish account events", zap.Error(err))
	}

	accountAggregate.MarkEventsAsCommitted()
	
	s.logger.Info("Account created successfully", 
		zap.String("accountNumber", accountNumber),
		zap.Float64("initialCash", initialCash))

	return accountAggregate.Account, nil
}

func (s *AccountService) GetAccount(ctx context.Context, accountNumber string) (*entities.Account, error) {
	events, err := s.eventStore.GetEvents(ctx, accountNumber, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to load account events: %w", err)
	}

	if len(events) == 0 {
		return nil, fmt.Errorf("account not found: %s", accountNumber)
	}

	accountAggregate := aggregates.NewAccountAggregate(accountNumber)
	err = accountAggregate.LoadFromHistory(events)
	if err != nil {
		return nil, fmt.Errorf("failed to rebuild account aggregate: %w", err)
	}

	return accountAggregate.Account, nil
}

func (s *AccountService) ReserveMargin(ctx context.Context, accountNumber, orderID, symbol string, amount float64) error {
	events, err := s.eventStore.GetEvents(ctx, accountNumber, 0)
	if err != nil {
		return fmt.Errorf("failed to load account events: %w", err)
	}

	if len(events) == 0 {
		return fmt.Errorf("account not found: %s", accountNumber)
	}

	accountAggregate := aggregates.NewAccountAggregate(accountNumber)
	err = accountAggregate.LoadFromHistory(events)
	if err != nil {
		return fmt.Errorf("failed to rebuild account aggregate: %w", err)
	}

	err = accountAggregate.ReserveMargin(orderID, symbol, amount)
	if err != nil {
		return fmt.Errorf("failed to reserve margin: %w", err)
	}

	err = s.eventStore.AppendEvents(ctx, accountAggregate.GetID(), accountAggregate.GetVersion()-2, accountAggregate.GetUncommittedEvents())
	if err != nil {
		return fmt.Errorf("failed to store margin reservation events: %w", err)
	}

	err = s.eventBus.Publish(ctx, accountAggregate.GetUncommittedEvents()...)
	if err != nil {
		s.logger.Error("Failed to publish margin reservation events", zap.Error(err))
	}

	accountAggregate.MarkEventsAsCommitted()
	
	s.logger.Info("Margin reserved successfully", 
		zap.String("accountNumber", accountNumber),
		zap.String("orderID", orderID),
		zap.Float64("amount", amount))

	return nil
}

func (s *AccountService) ReleaseMargin(ctx context.Context, accountNumber, orderID string) error {
	events, err := s.eventStore.GetEvents(ctx, accountNumber, 0)
	if err != nil {
		return fmt.Errorf("failed to load account events: %w", err)
	}

	if len(events) == 0 {
		return fmt.Errorf("account not found: %s", accountNumber)
	}

	accountAggregate := aggregates.NewAccountAggregate(accountNumber)
	err = accountAggregate.LoadFromHistory(events)
	if err != nil {
		return fmt.Errorf("failed to rebuild account aggregate: %w", err)
	}

	err = accountAggregate.ReleaseMargin(orderID)
	if err != nil {
		return fmt.Errorf("failed to release margin: %w", err)
	}

	err = s.eventStore.AppendEvents(ctx, accountAggregate.GetID(), accountAggregate.GetVersion()-2, accountAggregate.GetUncommittedEvents())
	if err != nil {
		return fmt.Errorf("failed to store margin release events: %w", err)
	}

	err = s.eventBus.Publish(ctx, accountAggregate.GetUncommittedEvents()...)
	if err != nil {
		s.logger.Error("Failed to publish margin release events", zap.Error(err))
	}

	accountAggregate.MarkEventsAsCommitted()
	
	s.logger.Info("Margin released successfully", 
		zap.String("accountNumber", accountNumber),
		zap.String("orderID", orderID))

	return nil
}

func (s *AccountService) ReserveStock(ctx context.Context, accountNumber, orderID, symbol string, quantity int64) error {
	events, err := s.eventStore.GetEvents(ctx, accountNumber, 0)
	if err != nil {
		return fmt.Errorf("failed to load account events: %w", err)
	}

	if len(events) == 0 {
		return fmt.Errorf("account not found: %s", accountNumber)
	}

	accountAggregate := aggregates.NewAccountAggregate(accountNumber)
	err = accountAggregate.LoadFromHistory(events)
	if err != nil {
		return fmt.Errorf("failed to rebuild account aggregate: %w", err)
	}

	err = accountAggregate.ReserveStock(orderID, symbol, quantity)
	if err != nil {
		return fmt.Errorf("failed to reserve stock: %w", err)
	}

	err = s.eventStore.AppendEvents(ctx, accountAggregate.GetID(), accountAggregate.GetVersion()-2, accountAggregate.GetUncommittedEvents())
	if err != nil {
		return fmt.Errorf("failed to store stock reservation events: %w", err)
	}

	err = s.eventBus.Publish(ctx, accountAggregate.GetUncommittedEvents()...)
	if err != nil {
		s.logger.Error("Failed to publish stock reservation events", zap.Error(err))
	}

	accountAggregate.MarkEventsAsCommitted()
	
	s.logger.Info("Stock reserved successfully", 
		zap.String("accountNumber", accountNumber),
		zap.String("orderID", orderID),
		zap.Int64("quantity", quantity))

	return nil
}

func (s *AccountService) ReleaseStock(ctx context.Context, accountNumber, orderID string) error {
	events, err := s.eventStore.GetEvents(ctx, accountNumber, 0)
	if err != nil {
		return fmt.Errorf("failed to load account events: %w", err)
	}

	if len(events) == 0 {
		return fmt.Errorf("account not found: %s", accountNumber)
	}

	accountAggregate := aggregates.NewAccountAggregate(accountNumber)
	err = accountAggregate.LoadFromHistory(events)
	if err != nil {
		return fmt.Errorf("failed to rebuild account aggregate: %w", err)
	}

	err = accountAggregate.ReleaseStock(orderID)
	if err != nil {
		return fmt.Errorf("failed to release stock: %w", err)
	}

	err = s.eventStore.AppendEvents(ctx, accountAggregate.GetID(), accountAggregate.GetVersion()-2, accountAggregate.GetUncommittedEvents())
	if err != nil {
		return fmt.Errorf("failed to store stock release events: %w", err)
	}

	err = s.eventBus.Publish(ctx, accountAggregate.GetUncommittedEvents()...)
	if err != nil {
		s.logger.Error("Failed to publish stock release events", zap.Error(err))
	}

	accountAggregate.MarkEventsAsCommitted()
	
	s.logger.Info("Stock released successfully", 
		zap.String("accountNumber", accountNumber),
		zap.String("orderID", orderID))

	return nil
}

func (s *AccountService) AddCash(ctx context.Context, accountNumber string, amount float64, reason string) error {
	events, err := s.eventStore.GetEvents(ctx, accountNumber, 0)
	if err != nil {
		return fmt.Errorf("failed to load account events: %w", err)
	}

	if len(events) == 0 {
		return fmt.Errorf("account not found: %s", accountNumber)
	}

	accountAggregate := aggregates.NewAccountAggregate(accountNumber)
	err = accountAggregate.LoadFromHistory(events)
	if err != nil {
		return fmt.Errorf("failed to rebuild account aggregate: %w", err)
	}

	err = accountAggregate.AddCash(amount, reason)
	if err != nil {
		return fmt.Errorf("failed to add cash: %w", err)
	}

	err = s.eventStore.AppendEvents(ctx, accountAggregate.GetID(), accountAggregate.GetVersion()-1, accountAggregate.GetUncommittedEvents())
	if err != nil {
		return fmt.Errorf("failed to store cash addition events: %w", err)
	}

	err = s.eventBus.Publish(ctx, accountAggregate.GetUncommittedEvents()...)
	if err != nil {
		s.logger.Error("Failed to publish cash addition events", zap.Error(err))
	}

	accountAggregate.MarkEventsAsCommitted()
	
	s.logger.Info("Cash added successfully", 
		zap.String("accountNumber", accountNumber),
		zap.Float64("amount", amount),
		zap.String("reason", reason))

	return nil
}

func (s *AccountService) AddStock(ctx context.Context, accountNumber, symbol string, quantity int64, reason string) error {
	events, err := s.eventStore.GetEvents(ctx, accountNumber, 0)
	if err != nil {
		return fmt.Errorf("failed to load account events: %w", err)
	}

	if len(events) == 0 {
		return fmt.Errorf("account not found: %s", accountNumber)
	}

	accountAggregate := aggregates.NewAccountAggregate(accountNumber)
	err = accountAggregate.LoadFromHistory(events)
	if err != nil {
		return fmt.Errorf("failed to rebuild account aggregate: %w", err)
	}

	err = accountAggregate.AddStock(symbol, quantity, reason)
	if err != nil {
		return fmt.Errorf("failed to add stock: %w", err)
	}

	err = s.eventStore.AppendEvents(ctx, accountAggregate.GetID(), accountAggregate.GetVersion()-1, accountAggregate.GetUncommittedEvents())
	if err != nil {
		return fmt.Errorf("failed to store stock addition events: %w", err)
	}

	err = s.eventBus.Publish(ctx, accountAggregate.GetUncommittedEvents()...)
	if err != nil {
		s.logger.Error("Failed to publish stock addition events", zap.Error(err))
	}

	accountAggregate.MarkEventsAsCommitted()
	
	s.logger.Info("Stock added successfully", 
		zap.String("accountNumber", accountNumber),
		zap.String("symbol", symbol),
		zap.Int64("quantity", quantity),
		zap.String("reason", reason))

	return nil
}