package invitation

import "errors"

var (
	ErrEmptyName      = errors.New("名前は必須です")
	ErrInvalidStatus  = errors.New("この操作は現在のステータスでは実行できません")
	ErrExpired        = errors.New("期限切れの招待は承認できません")
	ErrEmptyInvitedBy = errors.New("招待者は必須です")
)
