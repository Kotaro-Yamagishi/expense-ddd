package banktransfer

import "errors"

var (
	ErrInvalidStatus = errors.New("この操作は現在のステータスでは実行できません")
	ErrNoInvoices    = errors.New("振込対象の請求書が必要です")
	ErrInvalidAmount = errors.New("振込金額は0より大きい必要があります")
	ErrEmptyBankInfo = errors.New("振込先口座情報は必須です")
)
