package member_test

import (
	"testing"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/member"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestMember(t *testing.T) *member.Member {
	t.Helper()
	m, err := member.Add(
		member.OrganizationID("org-1"),
		"田中太郎",
		"tanaka@company.com",
		member.RoleMember,
	)
	require.NoError(t, err)
	return m
}

func newTestAdmin(t *testing.T) *member.Member {
	t.Helper()
	m, err := member.Add(
		member.OrganizationID("org-1"),
		"鈴木管理者",
		"suzuki@company.com",
		member.RoleManager,
	)
	require.NoError(t, err)
	return m
}

func TestAdd_正常系(t *testing.T) {
	t.Parallel()
	m := newTestMember(t)
	assert.Equal(t, member.StatusActive, m.Status())
	assert.Equal(t, member.RoleMember, m.Role())
	assert.Len(t, m.UncommittedEvents(), 1)
}

func TestAdd_異常系_名前が空(t *testing.T) {
	t.Parallel()
	_, err := member.Add(member.OrganizationID("org-1"), "", "tanaka@company.com", member.RoleMember)
	assert.ErrorIs(t, err, member.ErrEmptyName)
}

func TestChangeRole_正常系(t *testing.T) {
	t.Parallel()
	target := newTestMember(t)
	admin := newTestAdmin(t)

	err := target.ChangeRole(admin.ID(), admin.Role(), member.RoleViewer)
	require.NoError(t, err)
	assert.Equal(t, member.RoleViewer, target.Role())
}

func TestChangeRole_異常系_セルフ変更(t *testing.T) {
	t.Parallel()
	admin := newTestAdmin(t)

	err := admin.ChangeRole(admin.ID(), admin.Role(), member.RoleMember)
	assert.ErrorIs(t, err, member.ErrSelfRoleChange)
}

func TestChangeRole_異常系_管理者以外が変更(t *testing.T) {
	t.Parallel()
	target := newTestMember(t)
	nonAdmin := newTestMember(t)

	err := target.ChangeRole(nonAdmin.ID(), nonAdmin.Role(), member.RoleViewer)
	assert.ErrorIs(t, err, member.ErrNotAdmin)
}

func TestDisable_正常系(t *testing.T) {
	t.Parallel()
	target := newTestMember(t)
	admin := newTestAdmin(t)

	err := target.Disable(admin.ID())
	require.NoError(t, err)
	assert.Equal(t, member.StatusDisabled, target.Status())
}

func TestDisable_異常系_セルフ無効化(t *testing.T) {
	t.Parallel()
	admin := newTestAdmin(t)

	err := admin.Disable(admin.ID())
	assert.ErrorIs(t, err, member.ErrSelfDisable)
}

func TestDisable_異常系_無効済みを再度無効化(t *testing.T) {
	t.Parallel()
	target := newTestMember(t)
	admin := newTestAdmin(t)
	_ = target.Disable(admin.ID())

	err := target.Disable(admin.ID())
	assert.ErrorIs(t, err, member.ErrInvalidStatus)
}
