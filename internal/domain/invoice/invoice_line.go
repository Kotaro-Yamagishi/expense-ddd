package invoice

// InvoiceLine は請求書明細（内部エンティティ）
type InvoiceLine struct {
	id                 InvoiceLineID
	description        string
	taxRate            int // 10 or 8 (パーセント)
	amountExcludingTax Money
	taxAmount          Money
}

func NewInvoiceLine(description string, taxRate int, amountExcludingTax, taxAmount Money) InvoiceLine {
	return InvoiceLine{
		id:                 NewInvoiceLineID(),
		description:        description,
		taxRate:            taxRate,
		amountExcludingTax: amountExcludingTax,
		taxAmount:          taxAmount,
	}
}

func (l InvoiceLine) ID() InvoiceLineID         { return l.id }
func (l InvoiceLine) Description() string        { return l.description }
func (l InvoiceLine) TaxRate() int               { return l.taxRate }
func (l InvoiceLine) AmountExcludingTax() Money  { return l.amountExcludingTax }
func (l InvoiceLine) TaxAmount() Money           { return l.taxAmount }
func (l InvoiceLine) AmountIncludingTax() Money {
	return Money{amount: l.amountExcludingTax.amount + l.taxAmount.amount, currency: l.amountExcludingTax.currency}
}
