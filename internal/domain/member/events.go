package member

import (
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
)

const (
	AggregateTypeMember = "Member"

	EventTypeMemberAdded       = "member.added"
	EventTypeMemberRoleChanged = "member.role_changed"
	EventTypeMemberDisabled    = "member.disabled"
)

type MemberAdded struct {
	domain.DomainEvent
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

func NewMemberAdded(memberID, name, email, role string) MemberAdded {
	return MemberAdded{
		DomainEvent: domain.NewDomainEvent(memberID, AggregateTypeMember, EventTypeMemberAdded),
		Name:        name,
		Email:       email,
		Role:        role,
	}
}

type MemberRoleChanged struct {
	domain.DomainEvent
	OldRole string `json:"old_role"`
	NewRole string `json:"new_role"`
}

func NewMemberRoleChanged(memberID, oldRole, newRole string) MemberRoleChanged {
	return MemberRoleChanged{
		DomainEvent: domain.NewDomainEvent(memberID, AggregateTypeMember, EventTypeMemberRoleChanged),
		OldRole:     oldRole,
		NewRole:     newRole,
	}
}

type MemberDisabled struct {
	domain.DomainEvent
}

func NewMemberDisabled(memberID string) MemberDisabled {
	return MemberDisabled{
		DomainEvent: domain.NewDomainEvent(memberID, AggregateTypeMember, EventTypeMemberDisabled),
	}
}
