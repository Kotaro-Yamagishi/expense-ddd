package banktransfer_test

import (
	"testing"
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/banktransfer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestBankAccount() banktransfer.BankAccountInfo {
	return banktransfer.NewBankAccountInfo("みずほ銀行", "渋谷支店", "1234567", "カ）ABC")
}

func newTestTransfer(t *testing.T) *banktransfer.BankTransfer {
	t.Helper()
	bt, err := banktransfer.Generate(
		"INV-001", 132000, "JPY", newTestBankAccount(), time.Now().Add(30*24*time.Hour),
	)
	require.NoError(t, err)
	return bt
}

// --- Generate ---

func TestGenerate_正常系(t *testing.T) {
	t.Parallel()
	bt := newTestTransfer(t)
	assert.Equal(t, banktransfer.StatusCreated, bt.Status())
	assert.Equal(t, int64(132000), bt.Amount())
	assert.Len(t, bt.UncommittedEvents(), 1)
}

func TestGenerate_異常系_請求書IDなし(t *testing.T) {
	t.Parallel()
	_, err := banktransfer.Generate("", 132000, "JPY", newTestBankAccount(), time.Now())
	assert.ErrorIs(t, err, banktransfer.ErrNoInvoices)
}

func TestGenerate_異常系_金額0(t *testing.T) {
	t.Parallel()
	_, err := banktransfer.Generate("INV-001", 0, "JPY", newTestBankAccount(), time.Now())
	assert.ErrorIs(t, err, banktransfer.ErrInvalidAmount)
}

func TestGenerate_異常系_口座情報なし(t *testing.T) {
	t.Parallel()
	_, err := banktransfer.Generate("INV-001", 132000, "JPY",
		banktransfer.NewBankAccountInfo("", "", "", ""), time.Now())
	assert.ErrorIs(t, err, banktransfer.ErrEmptyBankInfo)
}

// --- Send ---

func TestSend_正常系(t *testing.T) {
	t.Parallel()
	bt := newTestTransfer(t)
	err := bt.Send()
	require.NoError(t, err)
	assert.Equal(t, banktransfer.StatusSent, bt.Status())
}

func TestSend_異常系_generated以外(t *testing.T) {
	t.Parallel()
	bt := newTestTransfer(t)
	_ = bt.Send()
	err := bt.Send()
	assert.ErrorIs(t, err, banktransfer.ErrInvalidStatus)
}

// --- Complete ---

func TestComplete_正常系(t *testing.T) {
	t.Parallel()
	bt := newTestTransfer(t)
	_ = bt.Send()
	err := bt.Complete()
	require.NoError(t, err)
	assert.Equal(t, banktransfer.StatusCompleted, bt.Status())
}

func TestComplete_異常系_sent以外(t *testing.T) {
	t.Parallel()
	bt := newTestTransfer(t)
	err := bt.Complete()
	assert.ErrorIs(t, err, banktransfer.ErrInvalidStatus)
}
