// Package types 定义全系统共享的核心领域类型。
package types

import (
	"time"
)

// Symbol 交易对标识
type Symbol string

// ChainID 链标识
type ChainID string

const (
	ChainETH     ChainID = "ETH"
	ChainBSC     ChainID = "BSC"
	ChainArbitrum ChainID = "ARBITRUM"
)

// OrderSide 订单方向
type OrderSide int8

const (
	OrderSideBuy  OrderSide = 1
	OrderSideSell OrderSide = -1
)

// OrderType 订单类型
type OrderType int8

const (
	OrderTypeLimit  OrderType = 1
	OrderTypeMarket OrderType = 2
	OrderTypeStop   OrderType = 3
)

// OrderStatus 订单状态
type OrderStatus int8

const (
	OrderStatusPending   OrderStatus = 0
	OrderStatusOpen      OrderStatus = 1
	OrderStatusFilled    OrderStatus = 2
	OrderStatusPartial   OrderStatus = 3
	OrderStatusCancelled OrderStatus = 4
	OrderStatusRejected  OrderStatus = 5
)

// Order 核心订单结构
type Order struct {
	ID           int64       `json:"id"`
	UserID       int64       `json:"user_id"`
	Symbol       Symbol      `json:"symbol"`
	Side         OrderSide   `json:"side"`
	Type         OrderType   `json:"type"`
	Price        string      `json:"price"`
	Quantity     string      `json:"quantity"`
	FilledQty    string      `json:"filled_qty"`
	RemainingQty string      `json:"remaining_qty"`
	Status       OrderStatus `json:"status"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// Trade 成交记录
type Trade struct {
	ID         int64     `json:"id"`
	TakerOrder int64     `json:"taker_order_id"`
	MakerOrder int64     `json:"maker_order_id"`
	Symbol     Symbol    `json:"symbol"`
	Side       OrderSide `json:"side"`
	Price      string    `json:"price"`
	Quantity   string    `json:"quantity"`
	Timestamp  time.Time `json:"timestamp"`
}

// Balance 用户余额
type Balance struct {
	UserID   int64  `json:"user_id"`
	Currency string `json:"currency"`
	Available string `json:"available"`
	Frozen   string `json:"frozen"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PriceData 三价数据
type PriceData struct {
	Symbol    Symbol    `json:"symbol"`
	IndexPrice string   `json:"index_price"`
	MarkPrice  string   `json:"mark_price"`
	LastPrice  string   `json:"last_price"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Deposit 充值记录
type Deposit struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	ChainID    ChainID   `json:"chain_id"`
	TxHash     string    `json:"tx_hash"`
	Currency   string    `json:"currency"`
	Amount     string    `json:"amount"`
	Confirmations int64  `json:"confirmations"`
	Status     int8      `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// Withdraw 提现记录
type Withdraw struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	ChainID    ChainID   `json:"chain_id"`
	Address    string    `json:"address"`
	Currency   string    `json:"currency"`
	Amount     string    `json:"amount"`
	Fee        string    `json:"fee"`
	TxHash     string    `json:"tx_hash,omitempty"`
	Status     int8      `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// JournalEntry 复式记账分录
type JournalEntry struct {
	ID           int64     `json:"id"`
	TxnID        string    `json:"txn_id"`
	UserID       int64     `json:"user_id"`
	Currency     string    `json:"currency"`
	Debit        string    `json:"debit"`
	Credit       string    `json:"credit"`
	BalanceAfter string    `json:"balance_after"`
	BizType      string    `json:"biz_type"`
	BizID        string    `json:"biz_id"`
	CreatedAt    time.Time `json:"created_at"`
}
