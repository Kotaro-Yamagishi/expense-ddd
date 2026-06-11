package command

import (
	"context"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/journalentry"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/service"
)

// SubmitInvoiceUsecase は請求書申請ユースケース（チェック + 仕訳生成 + 申請完了）
type SubmitInvoiceUsecase struct {
	invoiceRepo invoice.Repository
	journalRepo journalentry.Repository
	journalSvc  *service.InvoiceJournalService
	tx          domain.TransactionManager
}

func NewSubmitInvoiceUsecase(
	invoiceRepo invoice.Repository,
	journalRepo journalentry.Repository,
	journalSvc *service.InvoiceJournalService,
	tx domain.TransactionManager,
) *SubmitInvoiceUsecase {
	return &SubmitInvoiceUsecase{
		invoiceRepo: invoiceRepo,
		journalRepo: journalRepo,
		journalSvc:  journalSvc,
		tx:          tx,
	}
}

func (uc *SubmitInvoiceUsecase) Execute(ctx context.Context, invoiceID string) error {
	// 読み取りは tx 外
	inv, err := uc.invoiceRepo.FindByID(ctx, invoice.InvoiceID(invoiceID))
	if err != nil {
		return err
	}

	// インボイスチェック（received → journal_reviewing）
	if err := inv.CheckInvoice(); err != nil {
		return err
	}

	// 仕訳の自動生成
	je, err := uc.journalSvc.GenerateAccrualJournal(inv)
	if err != nil {
		return err
	}

	// 書き込みは tx 内
	return uc.tx.Do(ctx, func(txCtx context.Context) error {
		if err := uc.invoiceRepo.Save(txCtx, inv); err != nil {
			return err
		}
		return uc.journalRepo.Save(txCtx, je)
	})
}
