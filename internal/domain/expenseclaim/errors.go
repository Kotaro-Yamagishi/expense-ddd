package expenseclaim

import "errors"

var (
	ErrEmptyPurpose              = errors.New("用途は必須です")
	ErrInvalidAmount             = errors.New("金額は0より大きい必要があります")
	ErrNoReceipts                = errors.New("領収書は1枚以上必要です")
	ErrInvalidStatus             = errors.New("この操作は現在のステータスでは実行できません")
	ErrSelfApproval              = errors.New("自分自身の申請は承認できません")
	ErrEmptyRejectionReason      = errors.New("差し戻し理由は必須です")
	ErrNotApplicant              = errors.New("申請者本人のみ修正可能です")
	ErrCannotRejectAfterApproval = errors.New("承認済み以降は差し戻しできません")
)
