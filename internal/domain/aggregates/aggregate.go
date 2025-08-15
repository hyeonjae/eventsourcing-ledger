package aggregates

import (
	"eventsourcing-ledger/internal/domain/events"
)

type Aggregate interface {
	GetID() string
	GetVersion() int64
	GetUncommittedEvents() []events.Event
	MarkEventsAsCommitted()
	LoadFromHistory(events []events.Event) error
}

type BaseAggregate struct {
	ID                string
	Version           int64
	UncommittedEvents []events.Event
}

func (a *BaseAggregate) GetID() string {
	return a.ID
}

func (a *BaseAggregate) GetVersion() int64 {
	return a.Version
}

func (a *BaseAggregate) GetUncommittedEvents() []events.Event {
	return a.UncommittedEvents
}

func (a *BaseAggregate) MarkEventsAsCommitted() {
	a.UncommittedEvents = nil
}

func (a *BaseAggregate) ApplyEvent(event events.Event) {
	a.Version = event.GetVersion()
	a.UncommittedEvents = append(a.UncommittedEvents, event)
}