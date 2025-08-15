package aggregates

import (
	"encoding/json"
	"eventsourcing-ledger/internal/domain/entities"
	"eventsourcing-ledger/internal/domain/events"
	"fmt"
)

type OrderAggregate struct {
	BaseAggregate
	Order      *entities.Order
	Executions []*entities.Execution
}

func NewOrderAggregate(id string) *OrderAggregate {
	return &OrderAggregate{
		BaseAggregate: BaseAggregate{ID: id},
		Executions:    make([]*entities.Execution, 0),
	}
}

func (a *OrderAggregate) CreateOrder(accountNumber, symbol string, orderType entities.OrderType, quantity int64, price float64) error {
	var order *entities.Order
	
	if orderType == entities.OrderTypeBuy {
		buyOrder := entities.NewBuyOrder(accountNumber, symbol, quantity, price)
		order = &buyOrder.Order
	} else {
		sellOrder := entities.NewSellOrder(accountNumber, symbol, quantity, price)
		order = &sellOrder.Order
	}

	a.ID = order.ID
	
	eventData := events.OrderCreatedData{
		OrderID:       order.ID,
		AccountNumber: order.AccountNumber,
		Symbol:        order.Symbol,
		OrderType:     string(order.OrderType),
		Quantity:      order.Quantity,
		Price:         order.Price,
	}

	event, err := events.NewBaseEvent(a.ID, events.OrderCreatedEvent, a.Version+1, eventData)
	if err != nil {
		return fmt.Errorf("failed to create order created event: %w", err)
	}

	a.ApplyEvent(event)
	return nil
}

func (a *OrderAggregate) CancelOrder(reason string) error {
	if a.Order == nil {
		return fmt.Errorf("order not found")
	}

	if a.Order.Status == entities.OrderStatusCancelled {
		return fmt.Errorf("order already cancelled")
	}

	if a.Order.Status == entities.OrderStatusCompleted {
		return fmt.Errorf("cannot cancel completed order")
	}

	eventData := events.OrderCancelledData{
		OrderID: a.Order.ID,
		Reason:  reason,
	}

	event, err := events.NewBaseEvent(a.ID, events.OrderCancelledEvent, a.Version+1, eventData)
	if err != nil {
		return fmt.Errorf("failed to create order cancelled event: %w", err)
	}

	a.ApplyEvent(event)
	return nil
}

func (a *OrderAggregate) ExecuteOrder(quantity int64, price float64) error {
	if a.Order == nil {
		return fmt.Errorf("order not found")
	}

	if a.Order.Status == entities.OrderStatusCancelled {
		return fmt.Errorf("cannot execute cancelled order")
	}

	if a.Order.Status == entities.OrderStatusCompleted {
		return fmt.Errorf("order already completed")
	}

	remainingQty := a.Order.Quantity - a.Order.FilledQty
	if quantity > remainingQty {
		return fmt.Errorf("execution quantity %d exceeds remaining quantity %d", quantity, remainingQty)
	}

	execution := entities.NewExecution(a.Order.ID, quantity, price)
	
	eventData := events.ExecutionCreatedData{
		ExecutionID: execution.ID,
		OrderID:     execution.OrderID,
		Quantity:    execution.Quantity,
		Price:       execution.Price,
		Amount:      execution.Amount,
	}

	event, err := events.NewBaseEvent(a.ID, events.ExecutionCreatedEvent, a.Version+1, eventData)
	if err != nil {
		return fmt.Errorf("failed to create execution created event: %w", err)
	}

	a.ApplyEvent(event)
	return nil
}

func (a *OrderAggregate) LoadFromHistory(eventList []events.Event) error {
	for _, event := range eventList {
		if err := a.applyHistoricalEvent(event); err != nil {
			return fmt.Errorf("failed to apply historical event %s: %w", event.GetID(), err)
		}
		a.Version = event.GetVersion()
	}
	return nil
}

func (a *OrderAggregate) applyHistoricalEvent(event events.Event) error {
	switch event.GetEventType() {
	case events.OrderCreatedEvent:
		return a.applyOrderCreated(event)
	case events.OrderCancelledEvent:
		return a.applyOrderCancelled(event)
	case events.ExecutionCreatedEvent:
		return a.applyExecutionCreated(event)
	default:
		return fmt.Errorf("unknown event type: %s", event.GetEventType())
	}
}

func (a *OrderAggregate) applyOrderCreated(event events.Event) error {
	var data events.OrderCreatedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return err
	}

	a.Order = &entities.Order{
		ID:            data.OrderID,
		AccountNumber: data.AccountNumber,
		Symbol:        data.Symbol,
		OrderType:     entities.OrderType(data.OrderType),
		Quantity:      data.Quantity,
		Price:         data.Price,
		Status:        entities.OrderStatusPending,
		FilledQty:     0,
		CreatedAt:     event.GetTimestamp(),
		UpdatedAt:     event.GetTimestamp(),
	}

	return nil
}

func (a *OrderAggregate) applyOrderCancelled(event events.Event) error {
	if a.Order == nil {
		return fmt.Errorf("cannot cancel non-existent order")
	}

	a.Order.Status = entities.OrderStatusCancelled
	a.Order.UpdatedAt = event.GetTimestamp()
	return nil
}

func (a *OrderAggregate) applyExecutionCreated(event events.Event) error {
	var data events.ExecutionCreatedData
	if err := json.Unmarshal(event.GetData(), &data); err != nil {
		return err
	}

	if a.Order == nil {
		return fmt.Errorf("cannot execute non-existent order")
	}

	execution := &entities.Execution{
		ID:        data.ExecutionID,
		OrderID:   data.OrderID,
		Quantity:  data.Quantity,
		Price:     data.Price,
		Amount:    data.Amount,
		CreatedAt: event.GetTimestamp(),
	}

	a.Executions = append(a.Executions, execution)
	a.Order.FilledQty += execution.Quantity
	a.Order.UpdatedAt = event.GetTimestamp()

	if a.Order.FilledQty == a.Order.Quantity {
		a.Order.Status = entities.OrderStatusCompleted
	} else {
		a.Order.Status = entities.OrderStatusPartial
	}

	return nil
}