package journalentry

import (
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
)

const (
	AggregateTypeJournalEntry = "JournalEntry"

	EventTypeJournalEntryCreated   = "journal_entry.created"
	EventTypeJournalEntryConfirmed = "journal_entry.confirmed"
	EventTypeJournalEntryModified  = "journal_entry.modified"
)

type JournalEntryCreated struct {
	domain.DomainEvent
	EntryType  string `json:"entry_type"`
	SourceType string `json:"source_type"`
	SourceID   string `json:"source_id"`
	TotalDebit int64  `json:"total_debit"`
}

func NewJournalEntryCreated(id, entryType, sourceType, sourceID string, totalDebit int64) JournalEntryCreated {
	return JournalEntryCreated{
		DomainEvent: domain.NewDomainEvent(id, AggregateTypeJournalEntry, EventTypeJournalEntryCreated),
		EntryType:   entryType,
		SourceType:  sourceType,
		SourceID:    sourceID,
		TotalDebit:  totalDebit,
	}
}

type JournalEntryConfirmed struct {
	domain.DomainEvent
}

func NewJournalEntryConfirmed(id string) JournalEntryConfirmed {
	return JournalEntryConfirmed{
		DomainEvent: domain.NewDomainEvent(id, AggregateTypeJournalEntry, EventTypeJournalEntryConfirmed),
	}
}

type JournalEntryModified struct {
	domain.DomainEvent
}

func NewJournalEntryModified(id string) JournalEntryModified {
	return JournalEntryModified{
		DomainEvent: domain.NewDomainEvent(id, AggregateTypeJournalEntry, EventTypeJournalEntryModified),
	}
}
