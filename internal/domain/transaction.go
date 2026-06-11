package domain

import "context"

// TransactionManager はトランザクション管理のインターフェース
type TransactionManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}
