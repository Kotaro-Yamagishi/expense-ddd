package expenseclaim

import "context"

// Repository は経費精算申請の永続化インターフェース
type Repository interface {
	Save(ctx context.Context, claim *ExpenseClaim) error
	FindByID(ctx context.Context, id ExpenseClaimID) (*ExpenseClaim, error)
}
