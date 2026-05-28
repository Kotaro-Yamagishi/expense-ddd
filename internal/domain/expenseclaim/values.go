package expenseclaim

import (
	"fmt"

	"github.com/google/uuid"
)

// ExpenseClaimID は経費精算申請のID
type ExpenseClaimID string

func NewExpenseClaimID() ExpenseClaimID {
	return ExpenseClaimID(uuid.Must(uuid.NewV7()).String())
}

// UserID はユーザーへの参照（他集約のID）
type UserID string

// Money は金額の値オブジェクト（最小通貨単位で保持）
type Money struct {
	amount   int64
	currency string
}

func NewMoney(amount int64, currency string) (Money, error) {
	if amount <= 0 {
		return Money{}, fmt.Errorf("金額は0より大きい必要があります: %d", amount)
	}
	if currency == "" {
		return Money{}, fmt.Errorf("通貨コードは必須です")
	}
	return Money{amount: amount, currency: currency}, nil
}

func (m Money) Amount() int64    { return m.amount }
func (m Money) Currency() string { return m.currency }

// Status は経費精算申請のステータス
type Status string

const (
	StatusDraft             Status = "draft"
	StatusSubmitted         Status = "submitted"
	StatusConfirmed         Status = "confirmed"
	StatusApproved          Status = "approved"
	StatusAccountingChecked Status = "accounting_checked"
	StatusCompleted         Status = "completed"
	StatusRejected          Status = "rejected"
	StatusExpired           Status = "expired"
)

// ApproverRole は承認者のロール
type ApproverRole string

const (
	RoleConfirmer ApproverRole = "confirmer"
	RoleManager   ApproverRole = "manager"
	RoleDirector  ApproverRole = "director"
	RoleExecutive ApproverRole = "executive"
)

// ReceiptID は領収書のID
type ReceiptID string

func NewReceiptID() ReceiptID {
	return ReceiptID(uuid.Must(uuid.NewV7()).String())
}
