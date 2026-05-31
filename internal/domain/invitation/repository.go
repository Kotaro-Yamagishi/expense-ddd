package invitation

import "context"

type Repository interface {
	Save(ctx context.Context, inv *Invitation) error
	FindByID(ctx context.Context, id InvitationID) (*Invitation, error)
	CountActiveByEmail(ctx context.Context, orgID OrganizationID, email Email) (int, error)
}
