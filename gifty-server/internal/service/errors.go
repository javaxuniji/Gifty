package service

import "errors"

var (
	ErrUserExists         = errors.New("用户名已存在")
	ErrInvalidCredentials = errors.New("用户名或密码错误")
	ErrLedgerNotFound     = errors.New("账本不存在")
	ErrEntryNotFound      = errors.New("条目不存在")
	ErrAITaskNotFound     = errors.New("AI任务不存在")
	ErrAITaskNotReady     = errors.New("AI任务尚未完成")
	ErrPermissionDenied   = errors.New("权限不足")
)
