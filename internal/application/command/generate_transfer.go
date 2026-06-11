package command

import (
	"context"
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/banktransfer"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/service"
)

// GenerateTransferInput は振込データ生成の入力
type GenerateTransferInput struct {
	InvoiceID     string
	BankName      string
	BranchName    string
	AccountNumber string
	AccountHolder string
	ScheduledDate time.Time
}

// GenerateTransferUsecase は振込データ生成ユースケース
type GenerateTransferUsecase struct {
	invoiceRepo    invoice.Repository
	transferRepo   banktransfer.Repository
	eligibilitySvc *service.TransferEligibilityService
	tx             domain.TransactionManager
}

func NewGenerateTransferUsecase(
	invoiceRepo invoice.Repository,
	transferRepo banktransfer.Repository,
	eligibilitySvc *service.TransferEligibilityService,
	tx domain.TransactionManager,
) *GenerateTransferUsecase {
	return &GenerateTransferUsecase{
		invoiceRepo:    invoiceRepo,
		transferRepo:   transferRepo,
		eligibilitySvc: eligibilitySvc,
		tx:             tx,
	}
}

func (uc *GenerateTransferUsecase) Execute(ctx context.Context, input GenerateTransferInput) (string, error) {
	// 読み取りは tx 外
	if err := uc.eligibilitySvc.Validate(ctx, input.InvoiceID); err != nil {
		return "", err
	}

	inv, err := uc.invoiceRepo.FindByID(ctx, invoice.InvoiceID(input.InvoiceID))
	if err != nil {
		return "", err
	}

	bankInfo := banktransfer.NewBankAccountInfo(
		input.BankName, input.BranchName, input.AccountNumber, input.AccountHolder,
	)

	bt, err := banktransfer.Generate(
		input.InvoiceID,
		inv.TotalAmountInclTax().Amount(),
		inv.TotalAmountInclTax().Currency(),
		bankInfo,
		input.ScheduledDate,
	)
	if err != nil {
		return "", err
	}

	// 書き込みは tx 内
	if err := uc.tx.Do(ctx, func(txCtx context.Context) error {
		return uc.transferRepo.Save(txCtx, bt)
	}); err != nil {
		return "", err
	}

	return string(bt.ID()), nil
}
