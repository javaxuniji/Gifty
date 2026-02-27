package errcode

// General errors
const (
	Success         = 0
	ErrInvalidParam = 10001
	ErrUnauthorized = 10002
	ErrNotFound     = 10003
	ErrInternal     = 10004
)

// Auth errors
const (
	ErrUserExists       = 20001
	ErrInvalidPassword  = 20002
	ErrTokenExpired     = 20003
	ErrTokenInvalid     = 20004
)

// Ledger errors
const (
	ErrLedgerNotFound = 30001
	ErrLedgerExists   = 30002
)

// Entry errors
const (
	ErrEntryNotFound = 40001
)

// AI errors
const (
	ErrAITaskNotFound  = 50001
	ErrAITaskFailed    = 50002
	ErrAITaskPending   = 50003
	ErrImageUpload     = 50004
	ErrImageFormat     = 50005
)
