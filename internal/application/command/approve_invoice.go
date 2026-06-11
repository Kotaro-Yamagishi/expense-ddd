package command

import (
	"context"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
)

// ApproveInvoiceUsecase は請求書承認ユースケース
type ApproveInvoiceUsecase struct {
	invoiceRepo invoice.Repository
	tx          domain.TransactionManager
}

func NewApproveInvoiceUsecase(repo invoice.Repository, tx domain.TransactionManager) *ApproveInvoiceUsecase {
	return &ApproveInvoiceUsecase{invoiceRepo: repo, tx: tx}
}

func (uc *ApproveInvoiceUsecase) Execute(ctx context.Context, invoiceID, approverID, role string) error {
	// 読み取りは tx 外
	inv, err := uc.invoiceRepo.FindByID(ctx, invoice.InvoiceID(invoiceID))
	if err != nil {
		return err
	}
	if err := inv.Approve(invoice.UserID(approverID), invoice.ApproverRole(role)); err != nil {
		return err
	}
	// 書き込みは tx 内
	return uc.tx.Do(ctx, func(txCtx context.Context) error {
		return uc.invoiceRepo.Save(txCtx, inv)
	})
}
