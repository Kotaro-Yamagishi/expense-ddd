package member

import "context"

type Repository interface {
	Save(ctx context.Context, m *Member) error
	FindByID(ctx context.Context, id MemberID) (*Member, error)
	CountByOrgAndRole(ctx context.Context, orgID OrganizationID, role Role) (int, error)
}
