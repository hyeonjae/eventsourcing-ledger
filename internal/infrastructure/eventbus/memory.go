package eventbus

import (
	"context"
	"eventsourcing-ledger/internal/domain/events"
	"fmt"
	"sync"

	"go.uber.org/zap"
)

type InMemoryEventBus struct {
	handlers map[string][]EventHandler
	mutex    sync.RWMutex
	logger   *zap.Logger
}

func NewInMemoryEventBus(logger *zap.Logger) *InMemoryEventBus {
	return &InMemoryEventBus{
		handlers: make(map[string][]EventHandler),
		logger:   logger,
	}
}

func (eb *InMemoryEventBus) Subscribe(handler EventHandler) {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	for _, eventType := range handler.GetEventTypes() {
		eb.handlers[eventType] = append(eb.handlers[eventType], handler)
		eb.logger.Info("Subscribed handler", 
			zap.String("eventType", eventType),
			zap.String("handler", fmt.Sprintf("%T", handler)))
	}
}

func (eb *InMemoryEventBus) Publish(ctx context.Context, eventList ...events.Event) error {
	eb.mutex.RLock()
	defer eb.mutex.RUnlock()

	for _, event := range eventList {
		handlers, exists := eb.handlers[event.GetEventType()]
		if !exists {
			eb.logger.Debug("No handlers found for event type", 
				zap.String("eventType", event.GetEventType()))
			continue
		}

		for _, handler := range handlers {
			go func(h EventHandler, e events.Event) {
				if err := h.Handle(ctx, e); err != nil {
					eb.logger.Error("Handler failed to process event",
						zap.String("eventType", e.GetEventType()),
						zap.String("eventID", e.GetID()),
						zap.String("handler", fmt.Sprintf("%T", h)),
						zap.Error(err))
				} else {
					eb.logger.Debug("Event processed successfully",
						zap.String("eventType", e.GetEventType()),
						zap.String("eventID", e.GetID()),
						zap.String("handler", fmt.Sprintf("%T", h)))
				}
			}(handler, event)
		}
	}

	return nil
}

func (eb *InMemoryEventBus) Start(ctx context.Context) error {
	eb.logger.Info("InMemoryEventBus started")
	return nil
}

func (eb *InMemoryEventBus) Stop() error {
	eb.logger.Info("InMemoryEventBus stopped")
	return nil
}