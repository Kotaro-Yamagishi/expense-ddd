package invitation_test

import (
	"testing"
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invitation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestInvitation(t *testing.T) *invitation.Invitation {
	t.Helper()
	email, err := invitation.NewEmail("tanaka@company.com")
	require.NoError(t, err)
	inv, err := invitation.Create(
		"田中太郎",
		email,
		invitation.RoleMember,
		invitation.UserID("admin-1"),
		invitation.OrganizationID("org-1"),
		time.Now().Add(7*24*time.Hour),
	)
	require.NoError(t, err)
	return inv
}

func TestCreate_正常系(t *testing.T) {
	t.Parallel()
	inv := newTestInvitation(t)
	assert.Equal(t, invitation.StatusPending, inv.Status())
	assert.Len(t, inv.UncommittedEvents(), 1)
}

func TestCreate_異常系_名前が空(t *testing.T) {
	t.Parallel()
	email, _ := invitation.NewEmail("tanaka@company.com")
	_, err := invitation.Create("", email, invitation.RoleMember,
		invitation.UserID("admin-1"), invitation.OrganizationID("org-1"),
		time.Now().Add(7*24*time.Hour))
	assert.ErrorIs(t, err, invitation.ErrEmptyName)
}

func TestNewEmail_異常系_example_com(t *testing.T) {
	t.Parallel()
	_, err := invitation.NewEmail("test@example.com")
	assert.Error(t, err)
}

func TestAccept_正常系(t *testing.T) {
	t.Parallel()
	inv := newTestInvitation(t)
	_ = inv.MarkSent()

	err := inv.Accept()
	require.NoError(t, err)
	assert.Equal(t, invitation.StatusAccepted, inv.Status())
}

func TestAccept_異常系_pending状態から承認(t *testing.T) {
	t.Parallel()
	inv := newTestInvitation(t)
	// MarkSent をスキップ

	err := inv.Accept()
	assert.ErrorIs(t, err, invitation.ErrInvalidStatus)
}

func TestAccept_異常系_期限切れ(t *testing.T) {
	t.Parallel()
	email, _ := invitation.NewEmail("tanaka@company.com")
	inv, _ := invitation.Create("田中太郎", email, invitation.RoleMember,
		invitation.UserID("admin-1"), invitation.OrganizationID("org-1"),
		time.Now().Add(-1*time.Hour)) // 過去の期限
	_ = inv.MarkSent()

	err := inv.Accept()
	assert.ErrorIs(t, err, invitation.ErrExpired)
}

func TestCancel_正常系(t *testing.T) {
	t.Parallel()
	inv := newTestInvitation(t)
	_ = inv.MarkSent()

	err := inv.Cancel()
	require.NoError(t, err)
	assert.Equal(t, invitation.StatusCancelled, inv.Status())
}

func TestCancel_異常系_承認済みからキャンセル(t *testing.T) {
	t.Parallel()
	inv := newTestInvitation(t)
	_ = inv.MarkSent()
	_ = inv.Accept()

	err := inv.Cancel()
	assert.ErrorIs(t, err, invitation.ErrInvalidStatus)
}
