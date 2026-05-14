package journal

import "errors"

var (
	ErrIncompleteEntry    = errors.New("debit and credit entries are required")
	ErrDebitCreditMismatch = errors.New("debit amount does not equal credit amount")
	ErrTxnIDMismatch      = errors.New("debit and credit txn_id mismatch")
	ErrBizTypeMismatch    = errors.New("debit and credit biz_type mismatch")
)
