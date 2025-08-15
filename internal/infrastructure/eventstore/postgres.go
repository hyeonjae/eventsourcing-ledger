package eventstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"eventsourcing-ledger/internal/domain/events"
	"fmt"

	_ "github.com/lib/pq"
)

type PostgresEventStore struct {
	db *sql.DB
}

func NewPostgresEventStore(db *sql.DB) *PostgresEventStore {
	return &PostgresEventStore{db: db}
}

func (es *PostgresEventStore) AppendEvents(ctx context.Context, aggregateID string, expectedVersion int64, eventList []events.Event) error {
	tx, err := es.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var currentVersion int64
	err = tx.QueryRowContext(ctx, 
		`SELECT COALESCE(MAX(version), 0) FROM events WHERE aggregate_id = $1`, 
		aggregateID).Scan(&currentVersion)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("failed to get current version: %w", err)
	}

	if currentVersion != expectedVersion {
		return fmt.Errorf("version mismatch: expected %d, got %d", expectedVersion, currentVersion)
	}

	for i, event := range eventList {
		version := expectedVersion + int64(i) + 1
		_, err = tx.ExecContext(ctx,
			`INSERT INTO events (id, aggregate_id, event_type, version, data, timestamp) 
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			event.GetID(), event.GetAggregateID(), event.GetEventType(), 
			version, event.GetData(), event.GetTimestamp())
		if err != nil {
			return fmt.Errorf("failed to insert event: %w", err)
		}
	}

	return tx.Commit()
}

func (es *PostgresEventStore) GetEvents(ctx context.Context, aggregateID string, fromVersion int64) ([]events.Event, error) {
	rows, err := es.db.QueryContext(ctx,
		`SELECT id, aggregate_id, event_type, version, data, timestamp 
		 FROM events 
		 WHERE aggregate_id = $1 AND version > $2 
		 ORDER BY version ASC`,
		aggregateID, fromVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to query events: %w", err)
	}
	defer rows.Close()

	var eventList []events.Event
	for rows.Next() {
		var event events.BaseEvent
		err := rows.Scan(&event.ID, &event.AggregateID, &event.EventType, 
			&event.Version, &event.Data, &event.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		eventList = append(eventList, &event)
	}

	return eventList, rows.Err()
}

func (es *PostgresEventStore) GetAllEvents(ctx context.Context, fromTimestamp int64, limit int) ([]events.Event, error) {
	query := `SELECT id, aggregate_id, event_type, version, data, timestamp 
			  FROM events 
			  WHERE EXTRACT(EPOCH FROM timestamp) >= $1 
			  ORDER BY timestamp ASC`
	
	var rows *sql.Rows
	var err error
	
	if limit > 0 {
		query += " LIMIT $2"
		rows, err = es.db.QueryContext(ctx, query, fromTimestamp, limit)
	} else {
		rows, err = es.db.QueryContext(ctx, query, fromTimestamp)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to query all events: %w", err)
	}
	defer rows.Close()

	var eventList []events.Event
	for rows.Next() {
		var event events.BaseEvent
		err := rows.Scan(&event.ID, &event.AggregateID, &event.EventType, 
			&event.Version, &event.Data, &event.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		eventList = append(eventList, &event)
	}

	return eventList, rows.Err()
}

type PostgresSnapshot struct {
	db *sql.DB
}

func NewPostgresSnapshot(db *sql.DB) *PostgresSnapshot {
	return &PostgresSnapshot{db: db}
}

func (s *PostgresSnapshot) SaveSnapshot(ctx context.Context, aggregateID string, version int64, data []byte) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO snapshots (aggregate_id, version, data, created_at) 
		 VALUES ($1, $2, $3, NOW()) 
		 ON CONFLICT (aggregate_id) 
		 DO UPDATE SET version = $2, data = $3, created_at = NOW()`,
		aggregateID, version, data)
	return err
}

func (s *PostgresSnapshot) GetSnapshot(ctx context.Context, aggregateID string) (int64, []byte, error) {
	var version int64
	var data []byte
	
	err := s.db.QueryRowContext(ctx,
		`SELECT version, data FROM snapshots WHERE aggregate_id = $1`,
		aggregateID).Scan(&version, &data)
	
	if err == sql.ErrNoRows {
		return 0, nil, nil
	}
	if err != nil {
		return 0, nil, fmt.Errorf("failed to get snapshot: %w", err)
	}
	
	return version, data, nil
}