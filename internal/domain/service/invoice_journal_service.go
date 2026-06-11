package service

import (
	"fmt"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/journalentry"
)

// InvoiceJournalService は請求書から費用計上仕訳を生成するドメインサービス
type InvoiceJournalService struct{}

func NewInvoiceJournalService() *InvoiceJournalService {
	return &InvoiceJournalService{}
}

// GenerateAccrualJournal は請求書の明細から費用計上仕訳を生成する
func (s *InvoiceJournalService) GenerateAccrualJournal(inv *invoice.Invoice) (*journalentry.JournalEntry, error) {
	var lines []journalentry.JournalLine

	// 借方: 各明細の費用科目（税抜金額）
	for i, lineItem := range inv.Lines() {
		debitLine, err := journalentry.NewJournalLine(
			journalentry.SideDebit,
			"6000",
			fmt.Sprintf("費用科目（明細%d: %s）", i+1, lineItem.Description()),
			lineItem.AmountExcludingTax().Amount(),
			"taxable",
		)
		if err != nil {
			return nil, err
		}
		lines = append(lines, debitLine)
	}

	// 借方: 消費税の処理（適格/非適格で分岐）
	totalTax := inv.TotalTaxAmount().Amount()
	if totalTax > 0 {
		isQualified := inv.CheckResult() != nil && inv.CheckResult().IsQualified

		if isQualified {
			// 適格: 全額を仮払消費税に
			taxLine, err := journalentry.NewJournalLine(
				journalentry.SideDebit, "1500", "仮払消費税", totalTax, "taxable",
			)
			if err != nil {
				return nil, err
			}
			lines = append(lines, taxLine)
		} else {
			// 非適格: 経過措置で分割（2026/9/30 まで 80%控除）
			deductibleRate := 0.8
			deductibleTax := int64(float64(totalTax) * deductibleRate)
			nonDeductibleTax := totalTax - deductibleTax

			if deductibleTax > 0 {
				taxLine, err := journalentry.NewJournalLine(
					journalentry.SideDebit, "1500", "仮払消費税", deductibleTax, "taxable",
				)
				if err != nil {
					return nil, err
				}
				lines = append(lines, taxLine)
			}

			if nonDeductibleTax > 0 {
				nonDeductLine, err := journalentry.NewJournalLine(
					journalentry.SideDebit, "7100", "租税公課", nonDeductibleTax, "non_taxable",
				)
				if err != nil {
					return nil, err
				}
				lines = append(lines, nonDeductLine)
			}
		}
	}

	// 貸方: 未払金（税込合計）
	creditLine, err := journalentry.NewJournalLine(
		journalentry.SideCredit,
		"2100",
		"未払金",
		inv.TotalAmountInclTax().Amount(),
		"taxable",
	)
	if err != nil {
		return nil, err
	}
	lines = append(lines, creditLine)

	description := fmt.Sprintf("%s %s", inv.VendorName(), inv.InvoiceNumber())
	if inv.CheckResult() != nil && !inv.CheckResult().IsQualified {
		description += "（非適格・経過措置80%）"
	}

	return journalentry.CreateAccrual(
		journalentry.SourceTypeInvoice,
		string(inv.ID()),
		description,
		"", // department は経理が後で設定
		lines,
	)
}
