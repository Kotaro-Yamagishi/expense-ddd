package invoice_test

import (
	"testing"
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestLine(t *testing.T, desc string, taxRate int, amountExclTax, taxAmount int64) invoice.InvoiceLine {
	t.Helper()
	exclTax, _ := invoice.NewMoney(amountExclTax, "JPY")
	tax, _ := invoice.NewMoney(taxAmount, "JPY")
	return invoice.NewInvoiceLine(desc, taxRate, exclTax, tax)
}

func newTestInvoice(t *testing.T) *invoice.Invoice {
	t.Helper()
	regNum := "T1234567890123"
	inv, err := invoice.Receive(
		invoice.UserID("uploader-1"),
		"株式会社ABC",
		"INV-001",
		time.Now().Add(30*24*time.Hour),
		[]invoice.InvoiceLine{
			newTestLine(t, "サーバー保守", 10, 100000, 10000),
		},
		&regNum,
	)
	require.NoError(t, err)
	return inv
}

// --- Receive ---

func TestReceive_正常系(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	assert.Equal(t, invoice.StatusReceived, inv.Status())
	assert.Len(t, inv.UncommittedEvents(), 1)
	assert.Equal(t, int64(110000), inv.TotalAmountInclTax().Amount())
}

func TestReceive_異常系_取引先名が空(t *testing.T) {
	t.Parallel()
	_, err := invoice.Receive(
		invoice.UserID("u1"), "", "INV-001", time.Now(),
		[]invoice.InvoiceLine{newTestLine(t, "test", 10, 1000, 100)}, nil,
	)
	assert.ErrorIs(t, err, invoice.ErrEmptyVendorName)
}

func TestReceive_異常系_請求書番号が空(t *testing.T) {
	t.Parallel()
	_, err := invoice.Receive(
		invoice.UserID("u1"), "ABC", "", time.Now(),
		[]invoice.InvoiceLine{newTestLine(t, "test", 10, 1000, 100)}, nil,
	)
	assert.ErrorIs(t, err, invoice.ErrEmptyInvoiceNumber)
}

func TestReceive_異常系_明細なし(t *testing.T) {
	t.Parallel()
	_, err := invoice.Receive(
		invoice.UserID("u1"), "ABC", "INV-001", time.Now(),
		[]invoice.InvoiceLine{}, nil,
	)
	assert.ErrorIs(t, err, invoice.ErrNoLines)
}

// --- CheckInvoice ---

func TestCheckInvoice_正常系_適格(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	err := inv.CheckInvoice()
	require.NoError(t, err)
	assert.Equal(t, invoice.StatusJournalReviewing, inv.Status())
	assert.True(t, inv.CheckResult().IsQualified)
}

func TestCheckInvoice_正常系_非適格(t *testing.T) {
	t.Parallel()
	inv, _ := invoice.Receive(
		invoice.UserID("u1"), "ABC", "INV-001", time.Now(),
		[]invoice.InvoiceLine{newTestLine(t, "test", 10, 1000, 100)}, nil,
	)
	err := inv.CheckInvoice()
	require.NoError(t, err)
	assert.False(t, inv.CheckResult().IsQualified)
}

func TestCheckInvoice_異常系_received以外(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	err := inv.CheckInvoice() // checked から再度
	assert.ErrorIs(t, err, invoice.ErrInvalidStatus)
}

// --- Submit ---

func TestSubmit_正常系(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	err := inv.Submit()
	require.NoError(t, err)
	assert.Equal(t, invoice.StatusPendingApproval, inv.Status())
}

func TestSubmit_異常系_checked以外(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	err := inv.Submit() // received から直接
	assert.ErrorIs(t, err, invoice.ErrInvalidStatus)
}

// --- MoveToPendingApproval ---

func TestMoveToPendingApproval_正常系(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	err := inv.MoveToPendingApproval()
	require.NoError(t, err)
	assert.Equal(t, invoice.StatusPendingApproval, inv.Status())
}

func TestMoveToPendingApproval_異常系_journal_reviewing以外(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	err := inv.MoveToPendingApproval()
	assert.ErrorIs(t, err, invoice.ErrInvalidStatus)
}

// --- Approve ---

func TestApprove_正常系_単一ロール(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	_ = inv.Submit()
	inv.SetRequiredRoles([]invoice.ApproverRole{invoice.ApproverRoleManager})
	err := inv.Approve(invoice.UserID("approver-1"), invoice.ApproverRoleManager)
	require.NoError(t, err)
	assert.Equal(t, invoice.StatusApproved, inv.Status())
}

func TestApprove_正常系_複数ロール(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	_ = inv.Submit()
	inv.SetRequiredRoles([]invoice.ApproverRole{invoice.ApproverRoleManager, invoice.ApproverRoleDirector})

	// manager 承認後はまだ pending_approval
	err := inv.Approve(invoice.UserID("approver-1"), invoice.ApproverRoleManager)
	require.NoError(t, err)
	assert.Equal(t, invoice.StatusPendingApproval, inv.Status())

	// director も承認して approved
	err = inv.Approve(invoice.UserID("approver-2"), invoice.ApproverRoleDirector)
	require.NoError(t, err)
	assert.Equal(t, invoice.StatusApproved, inv.Status())
}

func TestApprove_異常系_不要なロール(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	_ = inv.Submit()
	inv.SetRequiredRoles([]invoice.ApproverRole{invoice.ApproverRoleManager})
	err := inv.Approve(invoice.UserID("approver-1"), invoice.ApproverRoleDirector)
	assert.ErrorIs(t, err, invoice.ErrRoleNotRequired)
}

func TestApprove_異常系_同じロールで二重承認(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	_ = inv.Submit()
	inv.SetRequiredRoles([]invoice.ApproverRole{invoice.ApproverRoleManager, invoice.ApproverRoleDirector})
	_ = inv.Approve(invoice.UserID("approver-1"), invoice.ApproverRoleManager)
	err := inv.Approve(invoice.UserID("approver-2"), invoice.ApproverRoleManager)
	assert.ErrorIs(t, err, invoice.ErrAlreadyApprovedByRole)
}

func TestApprove_異常系_セルフ承認(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	_ = inv.Submit()
	inv.SetRequiredRoles([]invoice.ApproverRole{invoice.ApproverRoleManager})
	err := inv.Approve(invoice.UserID("uploader-1"), invoice.ApproverRoleManager)
	assert.ErrorIs(t, err, invoice.ErrSelfApproval)
}

func TestApprove_異常系_submitted以外(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	err := inv.Approve(invoice.UserID("approver-1"), invoice.ApproverRoleManager)
	assert.ErrorIs(t, err, invoice.ErrInvalidStatus)
}

// --- Reject ---

func TestReject_正常系(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	_ = inv.Submit()
	err := inv.Reject(invoice.UserID("reviewer-1"), "金額が違う")
	require.NoError(t, err)
	assert.Equal(t, invoice.StatusRejected, inv.Status())
}

func TestReject_異常系_理由なし(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	_ = inv.Submit()
	err := inv.Reject(invoice.UserID("reviewer-1"), "")
	assert.ErrorIs(t, err, invoice.ErrEmptyRejectionReason)
}

// --- Revise ---

func TestRevise_正常系(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	_ = inv.Submit()
	_ = inv.Reject(invoice.UserID("reviewer-1"), "金額違い")

	err := inv.Revise(
		invoice.UserID("uploader-1"),
		[]invoice.InvoiceLine{newTestLine(t, "修正済み", 10, 200000, 20000)},
	)
	require.NoError(t, err)
	assert.Equal(t, invoice.StatusReceived, inv.Status())
	assert.Equal(t, int64(220000), inv.TotalAmountInclTax().Amount())
}

func TestRevise_異常系_rejected以外(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	err := inv.Revise(invoice.UserID("uploader-1"),
		[]invoice.InvoiceLine{newTestLine(t, "x", 10, 1000, 100)})
	assert.ErrorIs(t, err, invoice.ErrInvalidStatus)
}

func TestRevise_異常系_本人以外(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	_ = inv.Submit()
	_ = inv.Reject(invoice.UserID("reviewer-1"), "理由")

	err := inv.Revise(invoice.UserID("other-user"),
		[]invoice.InvoiceLine{newTestLine(t, "x", 10, 1000, 100)})
	assert.ErrorIs(t, err, invoice.ErrNotUploader)
}

// --- MarkAsPaid ---

func TestMarkAsPaid_正常系(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	_ = inv.CheckInvoice()
	_ = inv.MoveToPendingApproval()
	inv.SetRequiredRoles([]invoice.ApproverRole{invoice.ApproverRoleManager})
	_ = inv.Approve(invoice.UserID("approver-1"), invoice.ApproverRoleManager)
	err := inv.MarkAsPaid()
	require.NoError(t, err)
	assert.Equal(t, invoice.StatusPaid, inv.Status())
}

func TestMarkAsPaid_異常系_approved以外(t *testing.T) {
	t.Parallel()
	inv := newTestInvoice(t)
	err := inv.MarkAsPaid()
	assert.ErrorIs(t, err, invoice.ErrInvalidStatus)
}
