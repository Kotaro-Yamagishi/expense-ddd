package command

import (
	"context"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/journalentry"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/service"
)

// ConfirmJournalUsecase は仕訳確定ユースケース
type ConfirmJournalUsecase struct {
	journalRepo     journalentry.Repository
	invoiceRepo     invoice.Repository
	approvalRuleSvc *service.ApprovalRuleService
	tx              domain.TransactionManager
}

func NewConfirmJournalUsecase(
	journalRepo journalentry.Repository,
	invoiceRepo invoice.Repository,
	approvalRuleSvc *service.ApprovalRuleService,
	tx domain.TransactionManager,
) *ConfirmJournalUsecase {
	return &ConfirmJournalUsecase{
		journalRepo:     journalRepo,
		invoiceRepo:     invoiceRepo,
		approvalRuleSvc: approvalRuleSvc,
		tx:              tx,
	}
}

func (uc *ConfirmJournalUsecase) Execute(ctx context.Context, journalID string) error {
	// 読み取りは tx 外
	je, err := uc.journalRepo.FindByID(ctx, journalentry.JournalEntryID(journalID))
	if err != nil {
		return err
	}
	if err := je.Confirm(); err != nil {
		return err
	}

	// 書き込みは tx 内
	return uc.tx.Do(ctx, func(txCtx context.Context) error {
		if err := uc.journalRepo.Save(txCtx, je); err != nil {
			return err
		}

		// 仕訳の発生元が請求書の場合、請求書を承認待ちに遷移
		if je.SourceType() == journalentry.SourceTypeInvoice {
			inv, err := uc.invoiceRepo.FindByID(txCtx, invoice.InvoiceID(je.SourceID()))
			if err != nil {
				return err
			}
			if err := inv.MoveToPendingApproval(); err != nil {
				return err // journal_reviewing 以外の場合はスキップ
			}

			// 承認ルールから必要ロールを設定
			const defaultTenantID = "00000000-0000-7000-8000-000000000100"
			roles, err := uc.approvalRuleSvc.DetermineRequiredRoles(txCtx, defaultTenantID, inv.TotalAmountInclTax().Amount())
			if err != nil {
				return err
			}
			inv.SetRequiredRoles(roles)

			if err := uc.invoiceRepo.Save(txCtx, inv); err != nil {
				return err
			}
		}
		return nil
	})
}
