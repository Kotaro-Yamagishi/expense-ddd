package invitation

import (
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
)

// Invitation は招待（集約ルート）
type Invitation struct {
	id                InvitationID
	status            Status
	name              string
	email             Email
	initialRole       Role
	invitedBy         UserID
	organizationID    OrganizationID
	expiresAt         time.Time
	createdAt         time.Time
	version           int
	uncommittedEvents []domain.Event
}

// Create は招待を新規作成する
func Create(
	name string,
	email Email,
	initialRole Role,
	invitedBy UserID,
	organizationID OrganizationID,
	expiresAt time.Time,
) (*Invitation, error) {
	if name == "" {
		return nil, ErrEmptyName
	}
	if invitedBy == "" {
		return nil, ErrEmptyInvitedBy
	}

	inv := &Invitation{
		id:             NewInvitationID(),
		status:         StatusPending,
		name:           name,
		email:          email,
		initialRole:    initialRole,
		invitedBy:      invitedBy,
		organizationID: organizationID,
		expiresAt:      expiresAt,
		createdAt:      time.Now(),
		version:        0,
	}
	inv.addEvent(NewInvitationCreated(
		string(inv.id), string(email), name, string(initialRole),
	))
	return inv, nil
}

// MarkSent はメール送信成功を記録する
func (i *Invitation) MarkSent() error {
	if i.status != StatusPending && i.status != StatusFailed {
		return ErrInvalidStatus
	}
	i.status = StatusSent
	return nil
}

// MarkFailed はメール送信失敗を記録する
func (i *Invitation) MarkFailed() error {
	if i.status != StatusPending && i.status != StatusSent {
		return ErrInvalidStatus
	}
	i.status = StatusFailed
	return nil
}

// Accept は招待を承認する
func (i *Invitation) Accept() error {
	if i.status != StatusSent {
		return ErrInvalidStatus
	}
	if time.Now().After(i.expiresAt) {
		return ErrExpired
	}
	i.status = StatusAccepted
	i.addEvent(NewInvitationAccepted(string(i.id)))
	return nil
}

// Cancel は管理者が招待をキャンセルする
func (i *Invitation) Cancel() error {
	if i.status != StatusPending && i.status != StatusSent && i.status != StatusFailed {
		return ErrInvalidStatus
	}
	i.status = StatusCancelled
	i.addEvent(NewInvitationCancelled(string(i.id)))
	return nil
}

// Expire は招待を期限切れにする
func (i *Invitation) Expire() error {
	if i.status != StatusSent {
		return ErrInvalidStatus
	}
	i.status = StatusExpired
	return nil
}

// アクセサ
func (i *Invitation) ID() InvitationID               { return i.id }
func (i *Invitation) Status() Status                 { return i.status }
func (i *Invitation) Name() string                   { return i.name }
func (i *Invitation) Email() Email                   { return i.email }
func (i *Invitation) InitialRole() Role              { return i.initialRole }
func (i *Invitation) InvitedBy() UserID              { return i.invitedBy }
func (i *Invitation) OrganizationID() OrganizationID { return i.organizationID }
func (i *Invitation) ExpiresAt() time.Time           { return i.expiresAt }
func (i *Invitation) Version() int                   { return i.version }

func (i *Invitation) UncommittedEvents() []domain.Event { return i.uncommittedEvents }
func (i *Invitation) ClearEvents()                      { i.uncommittedEvents = nil }

func (i *Invitation) addEvent(event domain.Event) {
	i.uncommittedEvents = append(i.uncommittedEvents, event)
}
