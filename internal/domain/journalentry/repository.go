package journalentry

import "context"

type Repository interface {
	Save(ctx context.Context, je *JournalEntry) error
	FindByID(ctx context.Context, id JournalEntryID) (*JournalEntry, error)
	FindBySourceID(ctx context.Context, sourceType SourceType, sourceID string) ([]*JournalEntry, error)
}
