package member

import "errors"

var (
	ErrEmptyName     = errors.New("名前は必須です")
	ErrInvalidStatus = errors.New("この操作は現在のステータスでは実行できません")
	ErrSelfRoleChange = errors.New("自分自身のロールは変更できません")
	ErrNotAdmin      = errors.New("管理者のみロールを変更できます")
	ErrSelfDisable   = errors.New("自分自身のステータスは変更できません")
)
