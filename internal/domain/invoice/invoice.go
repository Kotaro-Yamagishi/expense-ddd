package invoice

import (
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
)

// ApprovalRecord は承認記録（VO）
type ApprovalRecord struct {
	approverID UserID
	role       ApproverRole
}

func (a ApprovalRecord) ApproverID() UserID  { return a.approverID }
func (a ApprovalRecord) Role() ApproverRole  { return a.role }

// Invoice は請求書（集約ルート）
type Invoice struct {
	id                 InvoiceID
	status             Status
	uploadedBy         UserID
	vendorName         string
	invoiceNumber      string
	receivedAt         time.Time
	dueDate            time.Time
	registrationNumber *string
	checkResult        *InvoiceCheckResult
	lines              []InvoiceLine
	totalAmountExclTax Money
	totalTaxAmount     Money
	totalAmountInclTax Money
	requiredRoles      []ApproverRole
	approvals          []ApprovalRecord
	version            int
	uncommittedEvents  []domain.Event
}

// Receive は請求書を受領する（OCR結果を手動入力で受け取る）
func Receive(
	uploadedBy UserID,
	vendorName string,
	invoiceNumber string,
	dueDate time.Time,
	lines []InvoiceLine,
	registrationNumber *string,
) (*Invoice, error) {
	if vendorName == "" {
		return nil, ErrEmptyVendorName
	}
	if invoiceNumber == "" {
		return nil, ErrEmptyInvoiceNumber
	}
	if len(lines) == 0 {
		return nil, ErrNoLines
	}

	// 明細から合計を計算
	var totalExclTax, totalTax int64
	currency := lines[0].AmountExcludingTax().Currency()
	for _, line := range lines {
		totalExclTax += line.AmountExcludingTax().Amount()
		totalTax += line.TaxAmount().Amount()
	}

	inv := &Invoice{
		id:                 NewInvoiceID(),
		status:             StatusReceived,
		uploadedBy:         uploadedBy,
		vendorName:         vendorName,
		invoiceNumber:      invoiceNumber,
		receivedAt:         time.Now(),
		dueDate:            dueDate,
		registrationNumber: registrationNumber,
		lines:              lines,
		totalAmountExclTax: Money{amount: totalExclTax, currency: currency},
		totalTaxAmount:     Money{amount: totalTax, currency: currency},
		totalAmountInclTax: Money{amount: totalExclTax + totalTax, currency: currency},
		version:            0,
	}
	inv.addEvent(NewInvoiceReceived(
		string(inv.id), vendorName, invoiceNumber, totalExclTax+totalTax,
	))
	return inv, nil
}

// CheckInvoice はインボイスチェックを実行する
func (inv *Invoice) CheckInvoice() error {
	if inv.status != StatusReceived {
		return ErrInvalidStatus
	}

	isQualified := inv.registrationNumber != nil && *inv.registrationNumber != ""
	var reasons []string
	if !isQualified {
		reasons = append(reasons, "登録番号がありません")
	}

	inv.checkResult = &InvoiceCheckResult{
		IsQualified: isQualified,
		Reasons:     reasons,
	}
	inv.status = StatusJournalReviewing
	inv.addEvent(NewInvoiceChecked(string(inv.id), isQualified))
	return nil
}

// Submit は申請を完了する
func (inv *Invoice) Submit() error {
	if inv.status != StatusJournalReviewing {
		return ErrInvalidStatus
	}
	inv.status = StatusPendingApproval
	inv.addEvent(NewInvoiceSubmitted(string(inv.id)))
	return nil
}

// MoveToPendingApproval は仕訳確定後に承認待ちに遷移する
func (inv *Invoice) MoveToPendingApproval() error {
	if inv.status != StatusJournalReviewing {
		return ErrInvalidStatus
	}
	inv.status = StatusPendingApproval
	inv.addEvent(NewInvoiceSubmitted(string(inv.id)))
	return nil
}

// MarkAsPaid は支払い完了を記録する
func (inv *Invoice) MarkAsPaid() error {
	if inv.status != StatusApproved {
		return ErrInvalidStatus
	}
	inv.status = StatusPaid
	inv.addEvent(NewInvoicePaid(string(inv.id)))
	return nil
}

// SetRequiredRoles は承認に必要なロールを設定する（ConfirmJournal 時に呼ばれる）
func (inv *Invoice) SetRequiredRoles(roles []ApproverRole) {
	inv.requiredRoles = roles
}

// Approve は請求書を承認する
func (inv *Invoice) Approve(approverID UserID, role ApproverRole) error {
	if inv.status != StatusPendingApproval {
		return ErrInvalidStatus
	}
	if approverID == inv.uploadedBy {
		return ErrSelfApproval
	}

	// このロールが必要ロールに含まれるか
	roleRequired := false
	for _, r := range inv.requiredRoles {
		if r == role {
			roleRequired = true
			break
		}
	}
	if !roleRequired {
		return ErrRoleNotRequired
	}

	// 同じロールで既に承認済みでないか
	for _, a := range inv.approvals {
		if a.role == role {
			return ErrAlreadyApprovedByRole
		}
	}

	inv.approvals = append(inv.approvals, ApprovalRecord{approverID: approverID, role: role})
	inv.addEvent(NewInvoiceApproved(string(inv.id), string(approverID), string(role)))

	// 全ロール承認完了チェック
	if inv.allRolesApproved() {
		inv.status = StatusApproved
	}

	return nil
}

func (inv *Invoice) allRolesApproved() bool {
	for _, required := range inv.requiredRoles {
		found := false
		for _, a := range inv.approvals {
			if a.role == required {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// Reject は請求書を差し戻す
func (inv *Invoice) Reject(rejectedBy UserID, reason string) error {
	if reason == "" {
		return ErrEmptyRejectionReason
	}
	if inv.status == StatusPaid {
		return ErrInvalidStatus
	}
	if inv.status != StatusPendingApproval {
		return ErrInvalidStatus
	}
	inv.status = StatusRejected
	inv.addEvent(NewInvoiceRejected(string(inv.id), string(rejectedBy), reason))
	return nil
}

// Revise は差し戻された請求書を修正する
func (inv *Invoice) Revise(operatorID UserID, lines []InvoiceLine) error {
	if inv.status == StatusPaid {
		return ErrInvalidStatus
	}
	if inv.status != StatusRejected {
		return ErrInvalidStatus
	}
	if operatorID != inv.uploadedBy {
		return ErrNotUploader
	}
	if len(lines) == 0 {
		return ErrNoLines
	}

	var totalExclTax, totalTax int64
	currency := lines[0].AmountExcludingTax().Currency()
	for _, line := range lines {
		totalExclTax += line.AmountExcludingTax().Amount()
		totalTax += line.TaxAmount().Amount()
	}

	inv.lines = lines
	inv.totalAmountExclTax = Money{amount: totalExclTax, currency: currency}
	inv.totalTaxAmount = Money{amount: totalTax, currency: currency}
	inv.totalAmountInclTax = Money{amount: totalExclTax + totalTax, currency: currency}
	inv.status = StatusReceived
	inv.checkResult = nil
	inv.addEvent(NewInvoiceRevised(string(inv.id)))
	return nil
}

// アクセサ
func (inv *Invoice) ID() InvoiceID                    { return inv.id }
func (inv *Invoice) Status() Status                   { return inv.status }
func (inv *Invoice) UploadedBy() UserID               { return inv.uploadedBy }
func (inv *Invoice) VendorName() string               { return inv.vendorName }
func (inv *Invoice) InvoiceNumber() string            { return inv.invoiceNumber }
func (inv *Invoice) ReceivedAt() time.Time            { return inv.receivedAt }
func (inv *Invoice) DueDate() time.Time               { return inv.dueDate }
func (inv *Invoice) RegistrationNumber() *string      { return inv.registrationNumber }
func (inv *Invoice) CheckResult() *InvoiceCheckResult { return inv.checkResult }
func (inv *Invoice) Lines() []InvoiceLine             { return inv.lines }
func (inv *Invoice) TotalAmountExclTax() Money        { return inv.totalAmountExclTax }
func (inv *Invoice) TotalTaxAmount() Money            { return inv.totalTaxAmount }
func (inv *Invoice) TotalAmountInclTax() Money        { return inv.totalAmountInclTax }
func (inv *Invoice) Version() int                     { return inv.version }
func (inv *Invoice) RequiredRoles() []ApproverRole    { return inv.requiredRoles }
func (inv *Invoice) Approvals() []ApprovalRecord      { return inv.approvals }

func (inv *Invoice) UncommittedEvents() []domain.Event { return inv.uncommittedEvents }
func (inv *Invoice) ClearEvents()                      { inv.uncommittedEvents = nil }

func (inv *Invoice) addEvent(event domain.Event) {
	inv.uncommittedEvents = append(inv.uncommittedEvents, event)
}

// Reconstruct は DB から読み取ったデータで請求書を復元する（リポジトリ専用）
func Reconstruct(
	id InvoiceID,
	status Status,
	uploadedBy UserID,
	vendorName string,
	invoiceNumber string,
	receivedAt time.Time,
	dueDate time.Time,
	registrationNumber *string,
	checkResult *InvoiceCheckResult,
	lines []InvoiceLine,
	totalAmountExclTax Money,
	totalTaxAmount Money,
	totalAmountInclTax Money,
	requiredRoles []ApproverRole,
	approvals []ApprovalRecord,
	version int,
) *Invoice {
	return &Invoice{
		id:                 id,
		status:             status,
		uploadedBy:         uploadedBy,
		vendorName:         vendorName,
		invoiceNumber:      invoiceNumber,
		receivedAt:         receivedAt,
		dueDate:            dueDate,
		registrationNumber: registrationNumber,
		checkResult:        checkResult,
		lines:              lines,
		totalAmountExclTax: totalAmountExclTax,
		totalTaxAmount:     totalTaxAmount,
		totalAmountInclTax: totalAmountInclTax,
		requiredRoles:      requiredRoles,
		approvals:          approvals,
		version:            version,
	}
}

// ReconstructApprovalRecord は DB から読み取った承認記録を復元する（リポジトリ専用）
func ReconstructApprovalRecord(approverID UserID, role ApproverRole) ApprovalRecord {
	return ApprovalRecord{approverID: approverID, role: role}
}

// ReconstructLine は DB から読み取ったデータで明細を復元する
func ReconstructLine(id InvoiceLineID, description string, taxRate int, amountExcludingTax, taxAmount Money) InvoiceLine {
	return InvoiceLine{
		id:                 id,
		description:        description,
		taxRate:            taxRate,
		amountExcludingTax: amountExcludingTax,
		taxAmount:          taxAmount,
	}
}
