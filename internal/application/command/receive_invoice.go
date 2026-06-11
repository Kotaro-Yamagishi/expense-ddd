package command

import (
	"context"
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
)

// ReceiveInvoiceInput は請求書受領の入力
type ReceiveInvoiceInput struct {
	UploadedBy         string
	VendorName         string
	InvoiceNumber      string
	DueDate            time.Time
	Lines              []InvoiceLineInput
	RegistrationNumber *string
}

type InvoiceLineInput struct {
	Description        string
	TaxRate            int
	AmountExcludingTax int64
	TaxAmount          int64
	Currency           string
}

// ReceiveInvoiceUsecase は請求書受領ユースケース
type ReceiveInvoiceUsecase struct {
	invoiceRepo invoice.Repository
	tx          domain.TransactionManager
}

func NewReceiveInvoiceUsecase(repo invoice.Repository, tx domain.TransactionManager) *ReceiveInvoiceUsecase {
	return &ReceiveInvoiceUsecase{invoiceRepo: repo, tx: tx}
}

func (uc *ReceiveInvoiceUsecase) Execute(ctx context.Context, input ReceiveInvoiceInput) (string, error) {
	var lines []invoice.InvoiceLine
	for _, l := range input.Lines {
		exclTax, err := invoice.NewMoney(l.AmountExcludingTax, l.Currency)
		if err != nil {
			return "", err
		}
		tax, err := invoice.NewMoney(l.TaxAmount, l.Currency)
		if err != nil {
			return "", err
		}
		lines = append(lines, invoice.NewInvoiceLine(l.Description, l.TaxRate, exclTax, tax))
	}

	inv, err := invoice.Receive(
		invoice.UserID(input.UploadedBy),
		input.VendorName,
		input.InvoiceNumber,
		input.DueDate,
		lines,
		input.RegistrationNumber,
	)
	if err != nil {
		return "", err
	}

	// 書き込みは tx 内
	if err := uc.tx.Do(ctx, func(txCtx context.Context) error {
		return uc.invoiceRepo.Save(txCtx, inv)
	}); err != nil {
		return "", err
	}

	return string(inv.ID()), nil
}
