package eventstore

import (
	"context"
	"eventsourcing-ledger/internal/domain/events"
)

type EventStore interface {
	AppendEvents(ctx context.Context, aggregateID string, expectedVersion int64, events []events.Event) error
	GetEvents(ctx context.Context, aggregateID string, fromVersion int64) ([]events.Event, error)
	GetAllEvents(ctx context.Context, fromTimestamp int64, limit int) ([]events.Event, error)
}

type Snapshot interface {
	SaveSnapshot(ctx context.Context, aggregateID string, version int64, data []byte) error
	GetSnapshot(ctx context.Context, aggregateID string) (version int64, data []byte, err error)
}