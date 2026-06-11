package command

import (
	"context"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/banktransfer"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/journalentry"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/service"
)

// CompleteTransferUsecase は振込完了 + 消込仕訳生成ユースケース
// BankTransfer.Complete() は StatusSent からしか呼べないため、
// Send() → Complete() の順で遷移させる。
type CompleteTransferUsecase struct {
	transferRepo banktransfer.Repository
	journalRepo  journalentry.Repository
	invoiceRepo  invoice.Repository
	clearingSvc  *service.ClearingJournalService
	tx           domain.TransactionManager
}

func NewCompleteTransferUsecase(
	transferRepo banktransfer.Repository,
	journalRepo journalentry.Repository,
	invoiceRepo invoice.Repository,
	clearingSvc *service.ClearingJournalService,
	tx domain.TransactionManager,
) *CompleteTransferUsecase {
	return &CompleteTransferUsecase{
		transferRepo: transferRepo,
		journalRepo:  journalRepo,
		invoiceRepo:  invoiceRepo,
		clearingSvc:  clearingSvc,
		tx:           tx,
	}
}

func (uc *CompleteTransferUsecase) Execute(ctx context.Context, transferID string) error {
	// 読み取りは tx 外
	bt, err := uc.transferRepo.FindByID(ctx, banktransfer.BankTransferID(transferID))
	if err != nil {
		return err
	}

	// Generated → Sent → Completed の順で遷移
	if bt.Status() == banktransfer.StatusCreated {
		if err := bt.Send(); err != nil {
			return err
		}
	}

	if err := bt.Complete(); err != nil {
		return err
	}

	// 消込仕訳を自動生成
	clearingJournal, err := uc.clearingSvc.GenerateClearingJournal(bt)
	if err != nil {
		return err
	}

	// 書き込みは tx 内（transfer + clearing journal + invoice を一括コミット）
	return uc.tx.Do(ctx, func(txCtx context.Context) error {
		if err := uc.transferRepo.Save(txCtx, bt); err != nil {
			return err
		}
		if err := uc.journalRepo.Save(txCtx, clearingJournal); err != nil {
			return err
		}

		// 請求書を支払済に遷移
		inv, err := uc.invoiceRepo.FindByID(txCtx, invoice.InvoiceID(bt.InvoiceID()))
		if err != nil {
			return err
		}
		if err := inv.MarkAsPaid(); err != nil {
			return err
		}
		return uc.invoiceRepo.Save(txCtx, inv)
	})
}
