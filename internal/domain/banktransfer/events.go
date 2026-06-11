package banktransfer

import (
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
)

const (
	AggregateTypeBankTransfer = "BankTransfer"

	EventTypeBankTransferGenerated = "bank_transfer.generated"
	EventTypeBankTransferSent      = "bank_transfer.sent"
	EventTypeBankTransferCompleted = "bank_transfer.completed"
)

type BankTransferGenerated struct {
	domain.DomainEvent
	InvoiceID string `json:"invoice_id"`
	Amount    int64  `json:"amount"`
}

func NewBankTransferGenerated(transferID, invoiceID string, amount int64) BankTransferGenerated {
	return BankTransferGenerated{
		DomainEvent: domain.NewDomainEvent(transferID, AggregateTypeBankTransfer, EventTypeBankTransferGenerated),
		InvoiceID:   invoiceID,
		Amount:      amount,
	}
}

type BankTransferSent struct {
	domain.DomainEvent
}

func NewBankTransferSent(transferID string) BankTransferSent {
	return BankTransferSent{
		DomainEvent: domain.NewDomainEvent(transferID, AggregateTypeBankTransfer, EventTypeBankTransferSent),
	}
}

type BankTransferCompleted struct {
	domain.DomainEvent
}

func NewBankTransferCompleted(transferID string) BankTransferCompleted {
	return BankTransferCompleted{
		DomainEvent: domain.NewDomainEvent(transferID, AggregateTypeBankTransfer, EventTypeBankTransferCompleted),
	}
}
