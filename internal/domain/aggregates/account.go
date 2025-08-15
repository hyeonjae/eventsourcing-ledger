package aggregates

import (
	"encoding/json"
	"eventsourcing-ledger/internal/domain/entities"
	"eventsourcing-ledger/internal/domain/events"
	"fmt"
)

type AccountAggregate struct {
	BaseAggregate
	Account       *entities.Account
	Margins       map[string]*entities.Margin
	ReservedStock map[string]*entities.ReservedStock
}

func NewAccountAggregate(accountNumber string) *AccountAggregate {
	return &AccountAggregate{
		BaseAggregate: BaseAggregate{ID: accountNumber},
		Margins:       make(map[string]*entities.Margin),
		ReservedStock: make(map[string]*entities.ReservedStock),
	}
}

func (a *AccountAggregate) CreateAccount(accountNumber string, initialCash float64) error {
	if a.Account != nil {
		return fmt.Errorf("account already exists")
	}

	eventData := events.AccountCreatedData{
		AccountNumber: accountNumber,
		InitialCash:   initialCash,
	}

	event, err := events.NewBaseEvent(accountNumber, events.AccountCreatedEvent, a.Version+1, eventData)
	if err != nil {
		return fmt.Errorf("failed to create account created event: %w", err)
	}

	a.ApplyEvent(event)
	return nil
}

func (a *AccountAggregate) ReserveMargin(orderID, symbol string, amount float64) error {
	if a.Account == nil {
		return fmt.Errorf("account not found")
	}

	if a.Account.CashBalance < amount {
		return fmt.Errorf("insufficient cash balance: required %.2f, available %.2f", amount, a.Account.CashBalance)
	}

	margin := entities.NewMargin(a.Account.AccountNumber, orderID, symbol, amount)
	
	marginEventData := events.MarginReservedData{
		MarginID:      margin.ID,
		AccountNumber: margin.AccountNumber,
		OrderID:       margin.OrderID,
		Symbol:        margin.Symbol,
		Amount:        margin.Amount,
	}

	marginEvent, err := events.NewBaseEvent(a.ID, events.MarginReservedEvent, a.Version+1, marginEventData)
	if err != nil {
		return fmt.Errorf("failed to create margin reserved event: %w", err)
	}

	cashEventData := events.CashDeductedData{
		AccountNumber: a.Account.AccountNumber,
		Amount:        amount,
		Reason:        fmt.Sprintf("Margin reserved for order %s", orderID),
	}

	cashEvent, err := events.NewBaseEvent(a.ID, events.CashDeductedEvent, a.Version+2, cashEventData)
	if err != nil {
		return fmt.Errorf("failed to create cash deducted event: %w", err)
	}

	a.ApplyEvent(marginEvent)
	a.ApplyEvent(cashEvent)
	return nil
}

func (a *AccountAggregate) ReleaseMargin(orderID string) error {
	var margin *entities.Margin
	var marginID string
	
	for id, m := range a.Margins {
		if m.OrderID == orderID {
			margin = m
			marginID = id
			break
		}
	}

	if margin == nil {
		return fmt.Errorf("no margin found for order %s", orderID)
	}

	marginEventData := events.MarginReleasedData{
		MarginID:      marginID,
		AccountNumber: margin.AccountNumber,
		OrderID:       margin.OrderID,
		Amount:        margin.Amount,
	}

	marginEvent, err := events.NewBaseEvent(a.ID, events.MarginReleasedEvent, a.Version+1, marginEventData)
	if err != nil {
		return fmt.Errorf("failed to create margin released event: %w", err)
	}

	cashEventData := events.CashAddedData{
		AccountNumber: a.Account.AccountNumber,
		Amount:        margin.Amount,
		Reason:        fmt.Sprintf("Margin released for order %s", orderID),
	}

	cashEvent, err := events.NewBaseEvent(a.ID, events.CashAddedEvent, a.Version+2, cashEventData)
	if err != nil {
		return fmt.Errorf("failed to create cash added event: %w", err)
	}

	a.ApplyEvent(marginEvent)
	a.ApplyEvent(cashEvent)
	return nil
}

func (a *AccountAggregate) ReserveStock(orderID, symbol string, quantity int64) error {
	if a.Account == nil {
		return fmt.Errorf("account not found")
	}

	available := a.Account.Holdings[symbol]
	if available < quantity {
		return fmt.Errorf("insufficient stock holdings: required %d, available %d", quantity, available)
	}

	reservedStock := entities.NewReservedStock(a.Account.AccountNumber, orderID, symbol, quantity)
	
	stockReservedEventData := events.StockReservedData{
		ReservedStockID: reservedStock.ID,
		AccountNumber:   reservedStock.AccountNumber,
		OrderID:         reservedStock.OrderID,
		Symbol:          reservedStock.Symbol,
		Quantity:        reservedStock.Quantity,
	}

	stockReservedEvent, err := events.NewBaseEvent(a.ID, events.StockReservedEvent, a.Version+1, stockReservedEventData)
	if err != nil {
		return fmt.Errorf("failed to create stock reserved event: %w", err)
	}

	stockDeductedEventData := events.StockDeductedData{
		AccountNumber: a.Account.AccountNumber,
		Symbol:        symbol,
		Quantity:      quantity,
		Reason:        fmt.Sprintf("Stock reserved for order %s", orderID),
	}

	stockDeductedEvent, err := events.NewBaseEvent(a.ID, events.StockDeductedEvent, a.Version+2, stockDeductedEventData)
	if err != nil {
		return fmt.Errorf("failed to create stock deducted event: %w", err)
	}

	a.ApplyEvent(stockReservedEvent)
	a.ApplyEvent(stockDeductedEvent)
	return nil
}

func (a *AccountAggregate) ReleaseStock(orderID string) error {
	var reservedStock *entities.ReservedStock
	var reservedStockID string
	
	for id, rs := range a.ReservedStock {
		if rs.OrderID == orderID {
			reservedStock = rs
			reservedStockID = id
			break
		}
	}

	if reservedStock == nil {
		return fmt.Errorf("no reserved stock found for order %s", orderID)
	}

	stockReleasedEventData := events.StockReleasedData{
		ReservedStockID: reservedStockID,
		AccountNumber:   reservedStock.AccountNumber,
		OrderID:         reservedStock.OrderID,
		Quantity:        reservedStock.Quantity,
	}

	stockReleasedEvent, err := events.NewBaseEvent(a.ID, events.StockReleasedEvent, a.Version+1, stockReleasedEventData)
	if err != nil {
		return fmt.Errorf("failed to create stock released event: %w", err)
	}

	stockAddedEventData := events.StockAddedData{
		AccountNumber: a.Account.AccountNumber,
		Symbol:        reservedStock.Symbol,
		Quantity:      reservedStock.Quantity,
		Reason:        fmt.Sprintf("Stock released for order %s", orderID),
	}

	stockAddedEvent, err := events.NewBaseEvent(a.ID, events.StockAddedEvent, a.Version+2, stockAddedEventData)
	if err != nil {
		return fmt.Errorf("failed to create stock added event: %w", err)
	}

	a.ApplyEvent(stockReleasedEvent)
	a.ApplyEvent(stockAddedEvent)
	return nil
}

func (a *AccountAggregate) AddCash(amount float64, reason string) error {
	eventData := events.CashAddedData{
		AccountNumber: a.Account.AccountNumber,
		Amount:        amount,
		Reason:        reason,
	}

	event, err := events.NewBaseEvent(a.ID, events.CashAddedEvent, a.Version+1, eventData)
	if err != nil {
		return fmt.Errorf("failed to create cash added event: %w", err)
	}

	a.ApplyEvent(event)
	return nil
}

func (a *AccountAggregate) AddStock(symbol string, quantity int64, reason string) error {
	eventData := events.StockAddedData{
		AccountNumber: a.Account.AccountNumber,
		Symbol:        symbol,
		Quantity:      quantity,
		Reason:        reason,
	}

	event, err := events.NewBaseEvent(a.ID, events.StockAddedEvent, a.Version+1, eventData)
	if err != nil {
		return fmt.Errorf("failed to create stock added event: %w", err)
	}

	a.ApplyEvent(event)
	return nil
}

func (a *AccountAggregate) LoadFromHistory(eventList []events.Event) error {
	for _, event := range eventList {
		if err := a.applyHistoricalEvent(event); err != nil {
			return fmt.Errorf("failed to apply historical event %s: %w", event.GetID(), err)
		}
		a.Version = event.GetVersion()
	}
	return nil
}

func (a *AccountAggregate) applyHistoricalEvent(event events.Event) error {
	switch event.GetEventType() {
	case events.AccountCreatedEvent:
		return a.applyAccountCreated(event)
	case events.MarginReservedEvent:
		return a.applyMarginReserved(event)
	case events.MarginReleasedEvent:
		return a.applyMarginReleased(event)
	case events.StockReservedEvent:
		return a.applyStockReserved(event)
	case events.StockReleasedEvent:
		return a.applyStockReleased(event)
	case events.CashDeductedEvent:
		return a.applyCashDeducted(event)
	case events.CashAddedEvent:
		return a.applyCashAdded(event)
	case events.StockDeductedEvent:
		return a.applyStockDeducted(event)
	case events.StockAddedEvent:
		return a.applyStockAdded(event)
	default:
		return fmt.Errorf("unknown event type: %s", event.GetEventType())
	}
}

func (a *AccountAggregate) applyAccountCreated(event events.Event) error {
	var data events.AccountCreatedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return err
	}

	a.Account = entities.NewAccount(data.AccountNumber, data.InitialCash)
	return nil
}

func (a *AccountAggregate) applyMarginReserved(event events.Event) error {
	var data events.MarginReservedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return err
	}

	margin := &entities.Margin{
		ID:            data.MarginID,
		AccountNumber: data.AccountNumber,
		OrderID:       data.OrderID,
		Symbol:        data.Symbol,
		Amount:        data.Amount,
		CreatedAt:     event.GetTimestamp(),
	}

	a.Margins[data.MarginID] = margin
	a.Account.Margins[data.OrderID] = data.Amount
	return nil
}

func (a *AccountAggregate) applyMarginReleased(event events.Event) error {
	var data events.MarginReleasedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return err
	}

	delete(a.Margins, data.MarginID)
	delete(a.Account.Margins, data.OrderID)
	return nil
}

func (a *AccountAggregate) applyStockReserved(event events.Event) error {
	var data events.StockReservedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return err
	}

	reservedStock := &entities.ReservedStock{
		ID:            data.ReservedStockID,
		AccountNumber: data.AccountNumber,
		OrderID:       data.OrderID,
		Symbol:        data.Symbol,
		Quantity:      data.Quantity,
		CreatedAt:     event.GetTimestamp(),
	}

	a.ReservedStock[data.ReservedStockID] = reservedStock
	a.Account.ReservedStock[data.OrderID] = data.Quantity
	return nil
}

func (a *AccountAggregate) applyStockReleased(event events.Event) error {
	var data events.StockReleasedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return err
	}

	delete(a.ReservedStock, data.ReservedStockID)
	delete(a.Account.ReservedStock, data.OrderID)
	return nil
}

func (a *AccountAggregate) applyCashDeducted(event events.Event) error {
	var data events.CashDeductedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return err
	}

	a.Account.CashBalance -= data.Amount
	a.Account.UpdatedAt = event.GetTimestamp()
	return nil
}

func (a *AccountAggregate) applyCashAdded(event events.Event) error {
	var data events.CashAddedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return err
	}

	a.Account.CashBalance += data.Amount
	a.Account.UpdatedAt = event.GetTimestamp()
	return nil
}

func (a *AccountAggregate) applyStockDeducted(event events.Event) error {
	var data events.StockDeductedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return err
	}

	a.Account.Holdings[data.Symbol] -= data.Quantity
	if a.Account.Holdings[data.Symbol] <= 0 {
		delete(a.Account.Holdings, data.Symbol)
	}
	a.Account.UpdatedAt = event.GetTimestamp()
	return nil
}

func (a *AccountAggregate) applyStockAdded(event events.Event) error {
	var data events.StockAddedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return err
	}

	a.Account.Holdings[data.Symbol] += data.Quantity
	a.Account.UpdatedAt = event.GetTimestamp()
	return nil
}