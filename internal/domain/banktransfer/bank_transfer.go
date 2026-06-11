package banktransfer

import (
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
)

// BankTransfer は振込（集約ルート）
type BankTransfer struct {
	id                BankTransferID
	status            Status
	invoiceID         string
	amount            int64
	currency          string
	bankAccountInfo   BankAccountInfo
	scheduledDate     time.Time
	sentAt            *time.Time
	completedAt       *time.Time
	version           int
	uncommittedEvents []domain.Event
}

// Generate は振込データを生成する
func Generate(invoiceID string, amount int64, currency string, bankAccountInfo BankAccountInfo, scheduledDate time.Time) (*BankTransfer, error) {
	if invoiceID == "" {
		return nil, ErrNoInvoices
	}
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	if bankAccountInfo.bankName == "" || bankAccountInfo.accountNumber == "" {
		return nil, ErrEmptyBankInfo
	}

	bt := &BankTransfer{
		id:              NewBankTransferID(),
		status:          StatusCreated,
		invoiceID:       invoiceID,
		amount:          amount,
		currency:        currency,
		bankAccountInfo: bankAccountInfo,
		scheduledDate:   scheduledDate,
		version:         0,
	}
	bt.addEvent(NewBankTransferGenerated(string(bt.id), invoiceID, amount))
	return bt, nil
}

// Send は振込データを銀行に送信したことを記録する
func (bt *BankTransfer) Send() error {
	if bt.status != StatusCreated {
		return ErrInvalidStatus
	}
	now := time.Now()
	bt.sentAt = &now
	bt.status = StatusSent
	bt.addEvent(NewBankTransferSent(string(bt.id)))
	return nil
}

// Complete は振込完了を記録する
func (bt *BankTransfer) Complete() error {
	if bt.status != StatusSent {
		return ErrInvalidStatus
	}
	now := time.Now()
	bt.completedAt = &now
	bt.status = StatusCompleted
	bt.addEvent(NewBankTransferCompleted(string(bt.id)))
	return nil
}

// アクセサ
func (bt *BankTransfer) ID() BankTransferID               { return bt.id }
func (bt *BankTransfer) Status() Status                   { return bt.status }
func (bt *BankTransfer) InvoiceID() string                { return bt.invoiceID }
func (bt *BankTransfer) Amount() int64                    { return bt.amount }
func (bt *BankTransfer) Currency() string                 { return bt.currency }
func (bt *BankTransfer) BankAccountInfo() BankAccountInfo { return bt.bankAccountInfo }
func (bt *BankTransfer) ScheduledDate() time.Time         { return bt.scheduledDate }
func (bt *BankTransfer) CompletedAt() *time.Time          { return bt.completedAt }
func (bt *BankTransfer) SentAt() *time.Time               { return bt.sentAt }
func (bt *BankTransfer) Version() int                     { return bt.version }

func (bt *BankTransfer) UncommittedEvents() []domain.Event { return bt.uncommittedEvents }
func (bt *BankTransfer) ClearEvents()                      { bt.uncommittedEvents = nil }

func (bt *BankTransfer) addEvent(event domain.Event) {
	bt.uncommittedEvents = append(bt.uncommittedEvents, event)
}

// Reconstruct は DB から読み取ったデータで振込を復元する（リポジトリ専用）
func Reconstruct(
	id BankTransferID,
	status Status,
	invoiceID string,
	amount int64,
	currency string,
	bankAccountInfo BankAccountInfo,
	scheduledDate time.Time,
	sentAt *time.Time,
	completedAt *time.Time,
	version int,
) *BankTransfer {
	return &BankTransfer{
		id:              id,
		status:          status,
		invoiceID:       invoiceID,
		amount:          amount,
		currency:        currency,
		bankAccountInfo: bankAccountInfo,
		scheduledDate:   scheduledDate,
		sentAt:          sentAt,
		completedAt:     completedAt,
		version:         version,
	}
}
