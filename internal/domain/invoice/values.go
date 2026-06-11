package invoice

import (
	"fmt"
	"github.com/google/uuid"
)

type InvoiceID string

func NewInvoiceID() InvoiceID {
	return InvoiceID(uuid.Must(uuid.NewV7()).String())
}

type InvoiceLineID string

func NewInvoiceLineID() InvoiceLineID {
	return InvoiceLineID(uuid.Must(uuid.NewV7()).String())
}

type UserID string

type Status string

const (
	StatusReceived         Status = "received"
	StatusJournalReviewing Status = "journal_reviewing"
	StatusPendingApproval  Status = "pending_approval"
	StatusApproved         Status = "approved"
	StatusPaid             Status = "paid"
	StatusRejected         Status = "rejected"
)

type Money struct {
	amount   int64
	currency string
}

func NewMoney(amount int64, currency string) (Money, error) {
	if amount < 0 {
		return Money{}, fmt.Errorf("金額は0以上である必要があります: %d", amount)
	}
	if currency == "" {
		return Money{}, fmt.Errorf("通貨コードは必須です")
	}
	return Money{amount: amount, currency: currency}, nil
}

func (m Money) Amount() int64    { return m.amount }
func (m Money) Currency() string { return m.currency }
func (m Money) Add(other Money) Money {
	return Money{amount: m.amount + other.amount, currency: m.currency}
}

type TaxCategory string

const (
	TaxCategoryStandard10 TaxCategory = "standard_10"
	TaxCategoryReduced8   TaxCategory = "reduced_8"
	TaxCategoryExempt     TaxCategory = "exempt"
)

type InvoiceCheckResult struct {
	IsQualified bool
	Reasons     []string
}

// ReconstructMoney は DB から復元するための関数
func ReconstructMoney(amount int64, currency string) Money {
	return Money{amount: amount, currency: currency}
}

type ApproverRole string

const (
	ApproverRoleManager   ApproverRole = "manager"
	ApproverRoleDirector  ApproverRole = "director"
	ApproverRoleExecutive ApproverRole = "executive"
)
