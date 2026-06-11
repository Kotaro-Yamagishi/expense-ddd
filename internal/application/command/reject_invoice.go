package command

import (
	"context"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
)

// RejectInvoiceUsecase は請求書差し戻しユースケース
type RejectInvoiceUsecase struct {
	invoiceRepo invoice.Repository
	tx          domain.TransactionManager
}

func NewRejectInvoiceUsecase(repo invoice.Repository, tx domain.TransactionManager) *RejectInvoiceUsecase {
	return &RejectInvoiceUsecase{invoiceRepo: repo, tx: tx}
}

func (uc *RejectInvoiceUsecase) Execute(ctx context.Context, invoiceID, rejectedBy, reason string) error {
	// 読み取りは tx 外
	inv, err := uc.invoiceRepo.FindByID(ctx, invoice.InvoiceID(invoiceID))
	if err != nil {
		return err
	}
	if err := inv.Reject(invoice.UserID(rejectedBy), reason); err != nil {
		return err
	}
	// 書き込みは tx 内
	return uc.tx.Do(ctx, func(txCtx context.Context) error {
		return uc.invoiceRepo.Save(txCtx, inv)
	})
}
