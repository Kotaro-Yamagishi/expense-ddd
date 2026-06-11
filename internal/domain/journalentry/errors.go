package journalentry

import "errors"

var (
	ErrDebitCreditMismatch = errors.New("借方合計と貸方合計が一致しません")
	ErrNoDebitLines        = errors.New("借方の仕訳行が必要です")
	ErrNoCreditLines       = errors.New("貸方の仕訳行が必要です")
	ErrEmptyAccountCode    = errors.New("勘定科目コードは必須です")
	ErrInvalidAmount       = errors.New("金額は0より大きい必要があります")
	ErrAlreadyConfirmed    = errors.New("確定済みの仕訳は修正できません")
	ErrInvalidStatus       = errors.New("この操作は現在のステータスでは実行できません")
	ErrEmptyDescription    = errors.New("摘要は必須です")
)
