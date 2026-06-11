package query

import (
	"context"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/infrastructure/repository"
)

// ListInvoicesUsecase は請求書一覧取得ユースケース
type ListInvoicesUsecase struct {
	invoiceRepo *repository.MySQLInvoiceRepository
}

func NewListInvoicesUsecase(repo *repository.MySQLInvoiceRepository) *ListInvoicesUsecase {
	return &ListInvoicesUsecase{invoiceRepo: repo}
}

func (uc *ListInvoicesUsecase) Execute(ctx context.Context) ([]repository.InvoiceListRow, error) {
	return uc.invoiceRepo.FindAllList(ctx)
}

// GetInvoiceDetailUsecase は請求書詳細取得ユースケース
type GetInvoiceDetailUsecase struct {
	invoiceRepo *repository.MySQLInvoiceRepository
}

func NewGetInvoiceDetailUsecase(repo *repository.MySQLInvoiceRepository) *GetInvoiceDetailUsecase {
	return &GetInvoiceDetailUsecase{invoiceRepo: repo}
}

func (uc *GetInvoiceDetailUsecase) Execute(ctx context.Context, invoiceID string) (*repository.InvoiceDetailRow, error) {
	return uc.invoiceRepo.FindDetailByID(ctx, invoiceID)
}
