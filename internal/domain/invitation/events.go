package invitation

import (
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
)

const (
	AggregateTypeInvitation = "Invitation"

	EventTypeInvitationCreated   = "invitation.created"
	EventTypeInvitationSent      = "invitation.sent"
	EventTypeInvitationAccepted  = "invitation.accepted"
	EventTypeInvitationCancelled = "invitation.cancelled"
	EventTypeInvitationExpired   = "invitation.expired"
)

type InvitationCreated struct {
	domain.DomainEvent
	Email       string `json:"email"`
	Name        string `json:"name"`
	InitialRole string `json:"initial_role"`
}

func NewInvitationCreated(invitationID, email, name, initialRole string) InvitationCreated {
	return InvitationCreated{
		DomainEvent: domain.NewDomainEvent(invitationID, AggregateTypeInvitation, EventTypeInvitationCreated),
		Email:       email,
		Name:        name,
		InitialRole: initialRole,
	}
}

type InvitationAccepted struct {
	domain.DomainEvent
}

func NewInvitationAccepted(invitationID string) InvitationAccepted {
	return InvitationAccepted{
		DomainEvent: domain.NewDomainEvent(invitationID, AggregateTypeInvitation, EventTypeInvitationAccepted),
	}
}

type InvitationCancelled struct {
	domain.DomainEvent
}

func NewInvitationCancelled(invitationID string) InvitationCancelled {
	return InvitationCancelled{
		DomainEvent: domain.NewDomainEvent(invitationID, AggregateTypeInvitation, EventTypeInvitationCancelled),
	}
}
