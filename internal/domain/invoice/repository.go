package invoice

import "context"

type Repository interface {
	Save(ctx context.Context, inv *Invoice) error
	FindByID(ctx context.Context, id InvoiceID) (*Invoice, error)
	FindAllByStatus(ctx context.Context, status Status) ([]*Invoice, error)
}
