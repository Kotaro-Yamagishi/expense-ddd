package service

import (
	"fmt"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/banktransfer"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/journalentry"
)

// ClearingJournalService は振込完了から消込仕訳を生成するドメインサービス
type ClearingJournalService struct{}

func NewClearingJournalService() *ClearingJournalService {
	return &ClearingJournalService{}
}

// GenerateClearingJournal は振込完了から消込仕訳を生成する
func (s *ClearingJournalService) GenerateClearingJournal(transfer *banktransfer.BankTransfer) (*journalentry.JournalEntry, error) {
	// 借方: 未払金
	debitLine, err := journalentry.NewJournalLine(
		journalentry.SideDebit,
		"2100",
		"未払金",
		transfer.Amount(),
		"taxable",
	)
	if err != nil {
		return nil, err
	}

	// 貸方: 普通預金
	creditLine, err := journalentry.NewJournalLine(
		journalentry.SideCredit,
		"1100",
		"普通預金",
		transfer.Amount(),
		"taxable",
	)
	if err != nil {
		return nil, err
	}

	description := fmt.Sprintf("振込消込 請求書ID: %s", transfer.InvoiceID())

	return journalentry.CreateClearing(
		journalentry.SourceTypeInvoice,
		transfer.InvoiceID(),
		description,
		[]journalentry.JournalLine{debitLine, creditLine},
	)
}
