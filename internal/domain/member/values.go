package member

import (
	"github.com/google/uuid"
)

// MemberID はメンバーのID
type MemberID string

func NewMemberID() MemberID {
	return MemberID(uuid.Must(uuid.NewV7()).String())
}

// UserID はユーザーへの参照
type UserID string

// OrganizationID は組織への参照
type OrganizationID string

// Role はメンバーのロール
type Role string

const (
	RoleManager   Role = "manager"
	RoleDirector  Role = "director"
	RoleExecutive Role = "executive"
	RoleMember    Role = "member"
	RoleViewer    Role = "viewer"
)

// Status はメンバーのステータス
type Status string

const (
	StatusActive   Status = "active"
	StatusDisabled Status = "disabled"
)
