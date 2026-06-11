package member

import (
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
)

// Member はメンバー（集約ルート）
type Member struct {
	id                MemberID
	organizationID    OrganizationID
	name              string
	email             string
	role              Role
	status            Status
	createdAt         time.Time
	version           int
	uncommittedEvents []domain.Event
}

// Add は招待承認後にメンバーを追加する
func Add(
	organizationID OrganizationID,
	name string,
	email string,
	role Role,
) (*Member, error) {
	if name == "" {
		return nil, ErrEmptyName
	}

	m := &Member{
		id:             NewMemberID(),
		organizationID: organizationID,
		name:           name,
		email:          email,
		role:           role,
		status:         StatusActive,
		createdAt:      time.Now(),
		version:        0,
	}
	m.addEvent(NewMemberAdded(
		string(m.id), name, email, string(role),
	))
	return m, nil
}

// ChangeRole はメンバーのロールを変更する
func (m *Member) ChangeRole(operatorID MemberID, operatorRole Role, newRole Role) error {
	if m.status != StatusActive {
		return ErrInvalidStatus
	}
	// manager, director, executive はロール変更可能
	if operatorRole != RoleManager && operatorRole != RoleDirector && operatorRole != RoleExecutive {
		return ErrNotAdmin
	}
	if operatorID == m.id {
		return ErrSelfRoleChange
	}
	// 注意: 「管理者が0人になるロール変更は不可」はドメインサービスでチェック
	oldRole := m.role
	m.role = newRole
	m.addEvent(NewMemberRoleChanged(string(m.id), string(oldRole), string(newRole)))
	return nil
}

// Disable はメンバーを無効化する
func (m *Member) Disable(operatorID MemberID) error {
	if m.status != StatusActive {
		return ErrInvalidStatus
	}
	if operatorID == m.id {
		return ErrSelfDisable
	}
	// 注意: 「唯一の管理者は無効化できない」はドメインサービスでチェック
	m.status = StatusDisabled
	m.addEvent(NewMemberDisabled(string(m.id)))
	return nil
}

// アクセサ
func (m *Member) ID() MemberID               { return m.id }
func (m *Member) OrganizationID() OrganizationID { return m.organizationID }
func (m *Member) Name() string               { return m.name }
func (m *Member) Email() string              { return m.email }
func (m *Member) Role() Role                 { return m.role }
func (m *Member) Status() Status             { return m.status }
func (m *Member) Version() int               { return m.version }

func (m *Member) UncommittedEvents() []domain.Event { return m.uncommittedEvents }
func (m *Member) ClearEvents()                      { m.uncommittedEvents = nil }

func (m *Member) addEvent(event domain.Event) {
	m.uncommittedEvents = append(m.uncommittedEvents, event)
}
