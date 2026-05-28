package expenseclaim_test

import (
	"testing"
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/expenseclaim"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestMoney(t *testing.T, amount int64) expenseclaim.Money {
	t.Helper()
	m, err := expenseclaim.NewMoney(amount, "JPY")
	require.NoError(t, err)
	return m
}

func newTestReceipt(t *testing.T, amount int64) expenseclaim.Receipt {
	t.Helper()
	m := newTestMoney(t, amount)
	return expenseclaim.NewReceipt("https://example.com/receipt.jpg", time.Now(), m, nil)
}

func newTestClaim(t *testing.T) *expenseclaim.ExpenseClaim {
	t.Helper()
	claim, err := expenseclaim.Create(
		expenseclaim.UserID("applicant-1"),
		newTestMoney(t, 300000),
		"大阪出張",
		[]expenseclaim.Receipt{newTestReceipt(t, 300000)},
	)
	require.NoError(t, err)
	return claim
}

// --- 申請（Submit）---

func TestSubmit_正常系(t *testing.T) {
	t.Parallel()
	claim := newTestClaim(t)

	err := claim.Submit()

	require.NoError(t, err)
	assert.Equal(t, expenseclaim.StatusSubmitted, claim.Status())
	assert.Len(t, claim.UncommittedEvents(), 1)
}

func TestSubmit_異常系_下書き以外から申請(t *testing.T) {
	t.Parallel()
	claim := newTestClaim(t)
	_ = claim.Submit() // submitted にする

	err := claim.Submit() // 再度 submit

	assert.ErrorIs(t, err, expenseclaim.ErrInvalidStatus)
	assert.Equal(t, expenseclaim.StatusSubmitted, claim.Status())
}

// --- 作成（Create）---

func TestCreate_異常系_用途が空(t *testing.T) {
	t.Parallel()
	m, _ := expenseclaim.NewMoney(300000, "JPY")
	receipt := expenseclaim.NewReceipt("https://example.com/r.jpg", time.Now(), m, nil)

	_, err := expenseclaim.Create(
		expenseclaim.UserID("applicant-1"),
		m,
		"", // 空の用途
		[]expenseclaim.Receipt{receipt},
	)

	assert.ErrorIs(t, err, expenseclaim.ErrEmptyPurpose)
}

func TestCreate_異常系_領収書なし(t *testing.T) {
	t.Parallel()
	m, _ := expenseclaim.NewMoney(300000, "JPY")

	_, err := expenseclaim.Create(
		expenseclaim.UserID("applicant-1"),
		m,
		"大阪出張",
		[]expenseclaim.Receipt{}, // 領収書なし
	)

	assert.ErrorIs(t, err, expenseclaim.ErrNoReceipts)
}

// --- 承認（Approve）---

func TestApprove_正常系(t *testing.T) {
	t.Parallel()
	claim := newTestClaim(t)
	_ = claim.Submit()
	_ = claim.Confirm(expenseclaim.UserID("confirmer-1"))

	err := claim.Approve(expenseclaim.UserID("manager-1"), expenseclaim.RoleManager)

	require.NoError(t, err)
	assert.Equal(t, expenseclaim.StatusApproved, claim.Status())
	assert.Len(t, claim.Approvals(), 1)
}

func TestApprove_異常系_セルフ承認(t *testing.T) {
	t.Parallel()
	claim := newTestClaim(t)
	_ = claim.Submit()
	_ = claim.Confirm(expenseclaim.UserID("confirmer-1"))

	// 申請者自身が承認しようとする
	err := claim.Approve(expenseclaim.UserID("applicant-1"), expenseclaim.RoleManager)

	assert.ErrorIs(t, err, expenseclaim.ErrSelfApproval)
	assert.Equal(t, expenseclaim.StatusConfirmed, claim.Status())
}

func TestApprove_異常系_確認済み以外から承認(t *testing.T) {
	t.Parallel()
	claim := newTestClaim(t)
	_ = claim.Submit()
	// Confirm をスキップ

	err := claim.Approve(expenseclaim.UserID("manager-1"), expenseclaim.RoleManager)

	assert.ErrorIs(t, err, expenseclaim.ErrInvalidStatus)
}

// --- 差し戻し（Reject）---

func TestReject_正常系(t *testing.T) {
	t.Parallel()
	claim := newTestClaim(t)
	_ = claim.Submit()
	_ = claim.Confirm(expenseclaim.UserID("confirmer-1"))

	err := claim.Reject(expenseclaim.UserID("confirmer-1"), "領収書が不鮮明")

	require.NoError(t, err)
	assert.Equal(t, expenseclaim.StatusRejected, claim.Status())
	assert.Len(t, claim.Rejections(), 1)
}

func TestReject_異常系_理由なし(t *testing.T) {
	t.Parallel()
	claim := newTestClaim(t)
	_ = claim.Submit()

	err := claim.Reject(expenseclaim.UserID("confirmer-1"), "")

	assert.ErrorIs(t, err, expenseclaim.ErrEmptyRejectionReason)
}

func TestReject_異常系_承認済みから差し戻し(t *testing.T) {
	t.Parallel()
	claim := newTestClaim(t)
	_ = claim.Submit()
	_ = claim.Confirm(expenseclaim.UserID("confirmer-1"))
	_ = claim.Approve(expenseclaim.UserID("manager-1"), expenseclaim.RoleManager)

	err := claim.Reject(expenseclaim.UserID("someone"), "理由")

	assert.ErrorIs(t, err, expenseclaim.ErrCannotRejectAfterApproval)
}

// --- 修正（Revise）---

func TestRevise_正常系(t *testing.T) {
	t.Parallel()
	claim := newTestClaim(t)
	_ = claim.Submit()
	_ = claim.Reject(expenseclaim.UserID("confirmer-1"), "金額が違う")

	newAmount := newTestMoney(t, 350000)
	newReceipt := newTestReceipt(t, 350000)
	err := claim.Revise(
		expenseclaim.UserID("applicant-1"),
		newAmount,
		"大阪出張（修正）",
		[]expenseclaim.Receipt{newReceipt},
	)

	require.NoError(t, err)
	assert.Equal(t, expenseclaim.StatusSubmitted, claim.Status())
}

func TestRevise_異常系_差し戻し以外から修正(t *testing.T) {
	t.Parallel()
	claim := newTestClaim(t)
	_ = claim.Submit()

	err := claim.Revise(
		expenseclaim.UserID("applicant-1"),
		newTestMoney(t, 300000),
		"修正",
		[]expenseclaim.Receipt{newTestReceipt(t, 300000)},
	)

	assert.ErrorIs(t, err, expenseclaim.ErrInvalidStatus)
}

func TestRevise_異常系_他人が修正(t *testing.T) {
	t.Parallel()
	claim := newTestClaim(t)
	_ = claim.Submit()
	_ = claim.Reject(expenseclaim.UserID("confirmer-1"), "理由")

	err := claim.Revise(
		expenseclaim.UserID("other-user"), // 申請者ではない
		newTestMoney(t, 300000),
		"修正",
		[]expenseclaim.Receipt{newTestReceipt(t, 300000)},
	)

	assert.ErrorIs(t, err, expenseclaim.ErrNotApplicant)
}
