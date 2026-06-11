package invoice

import "errors"

var (
	ErrInvalidStatus         = errors.New("この操作は現在のステータスでは実行できません")
	ErrEmptyVendorName       = errors.New("取引先名は必須です")
	ErrEmptyInvoiceNumber    = errors.New("請求書番号は必須です")
	ErrNoLines               = errors.New("明細は1行以上必要です")
	ErrInvalidAmount         = errors.New("金額が不正です")
	ErrSelfApproval          = errors.New("自分がアップロードした請求書は承認できません")
	ErrEmptyRejectionReason  = errors.New("差し戻し理由は必須です")
	ErrNotUploader           = errors.New("アップロードした本人のみ修正可能です")
	ErrAmountMismatch        = errors.New("明細の合計金額とヘッダーの合計金額が一致しません")
	ErrRoleNotRequired       = errors.New("このロールでの承認は不要です")
	ErrAlreadyApprovedByRole = errors.New("このロールでは既に承認済みです")
)
