package domain

import (
	"time"

	"github.com/google/uuid"
)

// Event はドメインイベントのインターフェース
type Event interface {
	GetEventType() string
	GetAggregateID() string
	GetOccurredAt() time.Time
}

// DomainEvent はドメインイベントの基盤構造体
type DomainEvent struct {
	EventID       string    `json:"event_id"`
	AggregateID   string    `json:"aggregate_id"`
	AggregateType string    `json:"aggregate_type"`
	EventType     string    `json:"event_type"`
	OccurredAt    time.Time `json:"occurred_at"`
}

func NewDomainEvent(aggregateID, aggregateType, eventType string) DomainEvent {
	return DomainEvent{
		EventID:       uuid.Must(uuid.NewV7()).String(),
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		EventType:     eventType,
		OccurredAt:    time.Now(),
	}
}

func (e DomainEvent) GetEventType() string     { return e.EventType }
func (e DomainEvent) GetAggregateID() string   { return e.AggregateID }
func (e DomainEvent) GetOccurredAt() time.Time { return e.OccurredAt }
