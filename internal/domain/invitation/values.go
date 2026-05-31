package invitation

import (
	"fmt"
	"net/mail"
	"strings"

	"github.com/google/uuid"
)

// InvitationID は招待のID
type InvitationID string

func NewInvitationID() InvitationID {
	return InvitationID(uuid.Must(uuid.NewV7()).String())
}

// UserID はユーザーへの参照
type UserID string

// OrganizationID は組織への参照
type OrganizationID string

// Email はメールアドレスの値オブジェクト
type Email string

func NewEmail(s string) (Email, error) {
	if s == "" {
		return "", fmt.Errorf("メールアドレスは必須です")
	}
	if _, err := mail.ParseAddress(s); err != nil {
		return "", fmt.Errorf("メールアドレスの形式が不正です: %s", s)
	}
	domain := strings.Split(s, "@")[1]
	if domain == "example.com" || domain == "example.org" || domain == "example.net" {
		return "", fmt.Errorf("利用できないメールアドレスです: %s", s)
	}
	return Email(s), nil
}

// Status は招待のステータス
type Status string

const (
	StatusPending   Status = "pending"
	StatusSent      Status = "sent"
	StatusAccepted  Status = "accepted"
	StatusCancelled Status = "cancelled"
	StatusExpired   Status = "expired"
	StatusFailed    Status = "failed"
)

// Role はメンバーのロール
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
	RoleViewer Role = "viewer"
)
