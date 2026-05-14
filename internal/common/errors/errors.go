package errors

import "fmt"

// ErrorCode 业务错误码
type ErrorCode int

const (
	// 通用错误 1000-1999
	ErrInternal     ErrorCode = 1000
	ErrInvalidParam ErrorCode = 1001
	ErrNotFound     ErrorCode = 1002
	ErrUnauthorized ErrorCode = 1003

	// 撮合错误 2000-2999
	ErrInsufficientBalance ErrorCode = 2000
	ErrOrderNotFound       ErrorCode = 2001
	ErrInvalidPrice        ErrorCode = 2002
	ErrOrderCompleted      ErrorCode = 2003

	// 账本错误 3000-3999
	ErrLedgerBalanceNotMatch ErrorCode = 3000
	ErrDoubleEntryViolation  ErrorCode = 3001

	// 钱包错误 4000-4999
	ErrChainNotSupported ErrorCode = 4000
	ErrTxFailed          ErrorCode = 4001
	ErrLowGas            ErrorCode = 4002

	// 风控错误 5000-5999
	ErrRiskLimitExceeded ErrorCode = 5000
	ErrRiskRuleTriggered ErrorCode = 5001
)

// BizError 业务错误
type BizError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Err     error     `json:"-"`
}

func (e *BizError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %s", e.Code, e.Message, e.Err.Error())
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *BizError) Unwrap() error { return e.Err }

func New(code ErrorCode, msg string) *BizError {
	return &BizError{Code: code, Message: msg}
}

func Wrap(code ErrorCode, msg string, err error) *BizError {
	return &BizError{Code: code, Message: msg, Err: err}
}
