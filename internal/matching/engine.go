// Package matching 撮合引擎模块接口定义。
package matching

import (
	"context"

	"github.com/easonspring/web3-exchange/internal/common/types"
)

// Engine 撮合引擎统一接口
type Engine interface {
	// Start 启动引擎
	Start(ctx context.Context) error
	// Stop 停止引擎
	Stop(ctx context.Context) error
	// SubmitOrder 提交订单
	SubmitOrder(ctx context.Context, order *types.Order) error
	// CancelOrder 取消订单
	CancelOrder(ctx context.Context, orderID int64, symbol types.Symbol) error
	// GetOrderBook 获取订单簿快照
	GetOrderBook(ctx context.Context, symbol types.Symbol, depth int) (*OrderBookSnapshot, error)
}

// OrderBookSnapshot 订单簿快照
type OrderBookSnapshot struct {
	Symbol types.Symbol  `json:"symbol"`
	Bids   []PriceLevel  `json:"bids"`
	Asks   []PriceLevel  `json:"asks"`
	SeqNum uint64        `json:"sequence"`
}

// PriceLevel 价格档位
type PriceLevel struct {
	Price    string `json:"price"`
	Quantity string `json:"quantity"`
	OrderNum int    `json:"order_num"`
}

// EngineEvent 引擎事件
type EngineEvent struct {
	Type  EventType
	Trade *types.Trade
	Order *types.Order
}

// EventType 事件类型
type EventType int8

const (
	EventTrade    EventType = 1
	EventOrderNew EventType = 2
	EventOrderDone EventType = 3
)

// ConsensusEngine 共识撮合接口（DEX 模式）
type ConsensusEngine interface {
	Engine
	// VerifyMatch 验证撮合结果
	VerifyMatch(ctx context.Context, trade *types.Trade) (bool, error)
	// SubmitProof 提交撮合证明到链上
	SubmitProof(ctx context.Context, trades []*types.Trade) (string, error)
}
