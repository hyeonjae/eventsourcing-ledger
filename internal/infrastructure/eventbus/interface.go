package eventbus

import (
	"context"
	"eventsourcing-ledger/internal/domain/events"
)

type EventHandler interface {
	Handle(ctx context.Context, event events.Event) error
	GetEventTypes() []string
}

type EventBus interface {
	Subscribe(handler EventHandler)
	Publish(ctx context.Context, events ...events.Event) error
	Start(ctx context.Context) error
	Stop() error
}