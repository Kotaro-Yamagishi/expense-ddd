package invoice

import (
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
)

const (
	AggregateTypeInvoice = "Invoice"

	EventTypeInvoiceReceived  = "invoice.received"
	EventTypeInvoiceChecked   = "invoice.checked"
	EventTypeInvoiceSubmitted = "invoice.submitted"
	EventTypeInvoiceApproved  = "invoice.approved"
	EventTypeInvoiceRejected  = "invoice.rejected"
	EventTypeInvoiceRevised   = "invoice.revised"
	EventTypeInvoicePaid      = "invoice.paid"
)

type InvoiceReceived struct {
	domain.DomainEvent
	VendorName    string `json:"vendor_name"`
	InvoiceNumber string `json:"invoice_number"`
	TotalAmount   int64  `json:"total_amount"`
}

func NewInvoiceReceived(invoiceID, vendorName, invoiceNumber string, totalAmount int64) InvoiceReceived {
	return InvoiceReceived{
		DomainEvent:   domain.NewDomainEvent(invoiceID, AggregateTypeInvoice, EventTypeInvoiceReceived),
		VendorName:    vendorName,
		InvoiceNumber: invoiceNumber,
		TotalAmount:   totalAmount,
	}
}

type InvoiceChecked struct {
	domain.DomainEvent
	IsQualified bool `json:"is_qualified"`
}

func NewInvoiceChecked(invoiceID string, isQualified bool) InvoiceChecked {
	return InvoiceChecked{
		DomainEvent: domain.NewDomainEvent(invoiceID, AggregateTypeInvoice, EventTypeInvoiceChecked),
		IsQualified: isQualified,
	}
}

type InvoiceSubmitted struct {
	domain.DomainEvent
}

func NewInvoiceSubmitted(invoiceID string) InvoiceSubmitted {
	return InvoiceSubmitted{
		DomainEvent: domain.NewDomainEvent(invoiceID, AggregateTypeInvoice, EventTypeInvoiceSubmitted),
	}
}

type InvoiceApproved struct {
	domain.DomainEvent
	ApproverID string `json:"approver_id"`
	Role       string `json:"role"`
}

func NewInvoiceApproved(invoiceID, approverID, role string) InvoiceApproved {
	return InvoiceApproved{
		DomainEvent: domain.NewDomainEvent(invoiceID, AggregateTypeInvoice, EventTypeInvoiceApproved),
		ApproverID:  approverID,
		Role:        role,
	}
}

type InvoiceRejected struct {
	domain.DomainEvent
	RejectedBy string `json:"rejected_by"`
	Reason     string `json:"reason"`
}

func NewInvoiceRejected(invoiceID, rejectedBy, reason string) InvoiceRejected {
	return InvoiceRejected{
		DomainEvent: domain.NewDomainEvent(invoiceID, AggregateTypeInvoice, EventTypeInvoiceRejected),
		RejectedBy:  rejectedBy,
		Reason:      reason,
	}
}

type InvoiceRevised struct {
	domain.DomainEvent
}

func NewInvoiceRevised(invoiceID string) InvoiceRevised {
	return InvoiceRevised{
		DomainEvent: domain.NewDomainEvent(invoiceID, AggregateTypeInvoice, EventTypeInvoiceRevised),
	}
}

type InvoicePaid struct {
	domain.DomainEvent
}

func NewInvoicePaid(invoiceID string) InvoicePaid {
	return InvoicePaid{
		DomainEvent: domain.NewDomainEvent(invoiceID, AggregateTypeInvoice, EventTypeInvoicePaid),
	}
}
