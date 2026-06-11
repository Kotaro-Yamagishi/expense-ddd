package query

import (
	"context"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/member"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/infrastructure/repository"
)

// CreateMemberUsecase はメンバー登録ユースケース
type CreateMemberUsecase struct {
	memberRepo *repository.MySQLMemberRepository
}

func NewCreateMemberUsecase(repo *repository.MySQLMemberRepository) *CreateMemberUsecase {
	return &CreateMemberUsecase{memberRepo: repo}
}

func (uc *CreateMemberUsecase) Execute(ctx context.Context, orgID, name, email, role string) (string, error) {
	m, err := member.Add(
		member.OrganizationID(orgID),
		name,
		email,
		member.Role(role),
	)
	if err != nil {
		return "", err
	}
	if err := uc.memberRepo.Save(ctx, m); err != nil {
		return "", err
	}
	return string(m.ID()), nil
}

// ListMembersUsecase はメンバー一覧取得ユースケース
type ListMembersUsecase struct {
	memberRepo *repository.MySQLMemberRepository
}

func NewListMembersUsecase(repo *repository.MySQLMemberRepository) *ListMembersUsecase {
	return &ListMembersUsecase{memberRepo: repo}
}

func (uc *ListMembersUsecase) Execute(ctx context.Context) ([]repository.MemberRow, error) {
	return uc.memberRepo.FindAll(ctx)
}
