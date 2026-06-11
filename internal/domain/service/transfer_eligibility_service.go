package service

import (
	"context"
	"fmt"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
)

// TransferEligibilityService は振込対象の請求書が全て承認済みか検証するドメインサービス
type TransferEligibilityService struct {
	invoiceRepo invoice.Repository
}

func NewTransferEligibilityService(invoiceRepo invoice.Repository) *TransferEligibilityService {
	return &TransferEligibilityService{invoiceRepo: invoiceRepo}
}

// Validate は指定された請求書が承認済みかを検証する
func (s *TransferEligibilityService) Validate(ctx context.Context, invoiceID string) error {
	inv, err := s.invoiceRepo.FindByID(ctx, invoice.InvoiceID(invoiceID))
	if err != nil {
		return err
	}
	if inv.Status() != invoice.StatusApproved {
		return fmt.Errorf("請求書 %s は承認済みではありません（現在のステータス: %s）", invoiceID, inv.Status())
	}
	return nil
}
