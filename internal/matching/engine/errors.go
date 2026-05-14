package engine

import "errors"

var (
	ErrEngineStopped = errors.New("matching engine stopped")
	ErrOrderNotFound = errors.New("order not found in order book")
)
