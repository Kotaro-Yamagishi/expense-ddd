package banktransfer

import "context"

type Repository interface {
	Save(ctx context.Context, bt *BankTransfer) error
	FindByID(ctx context.Context, id BankTransferID) (*BankTransfer, error)
	FindByInvoiceID(ctx context.Context, invoiceID string) (*BankTransfer, error)
}
