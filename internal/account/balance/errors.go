package balance

import "errors"

var (
	ErrInsufficientBalance = errors.New("insufficient available balance")
	ErrInsufficientFrozen  = errors.New("insufficient frozen balance")
	ErrBalanceNotFound     = errors.New("balance not found")
	ErrBalanceExists       = errors.New("balance already exists")
	ErrVersionConflict     = errors.New("balance version conflict")
)
