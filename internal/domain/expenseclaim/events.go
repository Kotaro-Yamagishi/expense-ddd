package expenseclaim

import (
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
)

const (
	AggregateTypeExpenseClaim = "ExpenseClaim"

	EventTypeExpenseClaimSubmitted         = "expense_claim.submitted"
	EventTypeExpenseClaimConfirmed         = "expense_claim.confirmed"
	EventTypeExpenseClaimApproved          = "expense_claim.approved"
	EventTypeExpenseClaimRejected          = "expense_claim.rejected"
	EventTypeExpenseClaimRevised           = "expense_claim.revised"
	EventTypeExpenseClaimAccountingChecked = "expense_claim.accounting_checked"
	EventTypeExpenseClaimCompleted         = "expense_claim.completed"
)

type ExpenseClaimSubmitted struct {
	domain.DomainEvent
	ApplicantID string `json:"applicant_id"`
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	Purpose     string `json:"purpose"`
}

func NewExpenseClaimSubmitted(claimID string, applicantID string, amount int64, currency, purpose string) ExpenseClaimSubmitted {
	return ExpenseClaimSubmitted{
		DomainEvent: domain.NewDomainEvent(claimID, AggregateTypeExpenseClaim, EventTypeExpenseClaimSubmitted),
		ApplicantID: applicantID,
		Amount:      amount,
		Currency:    currency,
		Purpose:     purpose,
	}
}

type ExpenseClaimConfirmed struct {
	domain.DomainEvent
	ConfirmerID string `json:"confirmer_id"`
}

func NewExpenseClaimConfirmed(claimID, confirmerID string) ExpenseClaimConfirmed {
	return ExpenseClaimConfirmed{
		DomainEvent: domain.NewDomainEvent(claimID, AggregateTypeExpenseClaim, EventTypeExpenseClaimConfirmed),
		ConfirmerID: confirmerID,
	}
}

type ExpenseClaimApproved struct {
	domain.DomainEvent
	ApproverID string `json:"approver_id"`
	Role       string `json:"role"`
}

func NewExpenseClaimApproved(claimID, approverID string, role ApproverRole) ExpenseClaimApproved {
	return ExpenseClaimApproved{
		DomainEvent: domain.NewDomainEvent(claimID, AggregateTypeExpenseClaim, EventTypeExpenseClaimApproved),
		ApproverID:  approverID,
		Role:        string(role),
	}
}

type ExpenseClaimRejected struct {
	domain.DomainEvent
	RejectedBy string `json:"rejected_by"`
	Reason     string `json:"reason"`
}

func NewExpenseClaimRejected(claimID, rejectedBy, reason string) ExpenseClaimRejected {
	return ExpenseClaimRejected{
		DomainEvent: domain.NewDomainEvent(claimID, AggregateTypeExpenseClaim, EventTypeExpenseClaimRejected),
		RejectedBy:  rejectedBy,
		Reason:      reason,
	}
}

type ExpenseClaimRevised struct {
	domain.DomainEvent
}

func NewExpenseClaimRevised(claimID string) ExpenseClaimRevised {
	return ExpenseClaimRevised{
		DomainEvent: domain.NewDomainEvent(claimID, AggregateTypeExpenseClaim, EventTypeExpenseClaimRevised),
	}
}
