// Package consensus 共识撮合引擎。
//
// 适用场景：机构间大额撮合、DEX ModeB、跨链原子交换
// 流程：多节点提交 → 排序 → 确定性撮合 → 结果共识 → 上链
package consensus

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/common/types"
)

// Round 共识轮次
type Round struct {
	ID        int64         `json:"id"`
	Orders    []*types.Order `json:"orders"`
	Trades    []*types.Trade `json:"trades"`
	IndexPrice decimal.Decimal `json:"index_price"`
	Status    string         `json:"status"` // pending / matched / settled
	CreatedAt time.Time      `json:"created_at"`
	SettledAt *time.Time     `json:"settled_at,omitempty"`
}

// Engine 共识撮合引擎
type Engine struct {
	mu         sync.Mutex
	rounds     []*Round
	seq        int64
	batchSize  int
	roundInterval time.Duration

	currentBatch []*types.Order
	lastRound    time.Time

	onRound func(ctx context.Context, round *Round) error
}

// NewEngine 创建共识撮合引擎
func NewEngine(batchSize int, interval time.Duration, onRound func(ctx context.Context, round *Round) error) *Engine {
	return &Engine{
		rounds:        make([]*Round, 0),
		batchSize:     batchSize,
		roundInterval: interval,
		currentBatch:  make([]*types.Order, 0),
		lastRound:     time.Now(),
		onRound:       onRound,
	}
}

// SubmitOrder 提交订单到共识队列
func (e *Engine) SubmitOrder(ctx context.Context, order *types.Order) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.currentBatch = append(e.currentBatch, order)

	if len(e.currentBatch) >= e.batchSize {
		return e.doRound(ctx)
	}
	if time.Since(e.lastRound) >= e.roundInterval && len(e.currentBatch) > 0 {
		return e.doRound(ctx)
	}
	return nil
}

// Flush 强制执行一轮共识
func (e *Engine) Flush(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.currentBatch) == 0 {
		return nil
	}
	return e.doRound(ctx)
}

// doRound 执行一轮共识撮合
func (e *Engine) doRound(ctx context.Context) error {
	e.seq++

	// 1. 对订单排序（时间优先）
	sorted := make([]*types.Order, len(e.currentBatch))
	copy(sorted, e.currentBatch)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].CreatedAt.Before(sorted[j].CreatedAt)
	})

	// 2. 确定性撮合（价格优先）
	trades := e.matchDeterministic(sorted)

	// 3. 创建共识轮次
	now := time.Now()
	round := &Round{
		ID:        e.seq,
		Orders:    sorted,
		Trades:    trades,
		Status:    "matched",
		CreatedAt: now,
	}

	// 4. 回调（如提交到链上）
	if e.onRound != nil {
		if err := e.onRound(ctx, round); err != nil {
			e.rounds = append(e.rounds, round)
			e.currentBatch = make([]*types.Order, 0)
			e.lastRound = now
			return fmt.Errorf("round callback: %w", err)
		}
		now2 := time.Now()
		round.SettledAt = &now2
		round.Status = "settled"
	}

	e.rounds = append(e.rounds, round)
	e.currentBatch = make([]*types.Order, 0)
	e.lastRound = now
	return nil
}

// matchDeterministic 确定性撮合（输入相同 → 输出相同）
func (e *Engine) matchDeterministic(orders []*types.Order) []*types.Trade {
	type orderItem struct {
		order *types.Order
		qty   decimal.Decimal
	}

	var buys, sells []orderItem
	for _, o := range orders {
		qty, _ := decimal.NewFromString(o.Quantity)
		item := orderItem{order: o, qty: qty}
		if o.Side == types.OrderSideBuy {
			buys = append(buys, item)
		} else {
			sells = append(sells, item)
		}
	}

	// 买价降序，卖价升序
	sort.Slice(buys, func(i, j int) bool {
		pi, _ := decimal.NewFromString(buys[i].order.Price)
		pj, _ := decimal.NewFromString(buys[j].order.Price)
		return pi.GreaterThan(pj)
	})
	sort.Slice(sells, func(i, j int) bool {
		pi, _ := decimal.NewFromString(sells[i].order.Price)
		pj, _ := decimal.NewFromString(sells[j].order.Price)
		return pi.LessThan(pj)
	})

	var trades []*types.Trade
	var bi, si int
	for bi < len(buys) && si < len(sells) {
		buyPrice, _ := decimal.NewFromString(buys[bi].order.Price)
		sellPrice, _ := decimal.NewFromString(sells[si].order.Price)
		if buyPrice.LessThan(sellPrice) {
			break
		}

		tradeQty := decimal.Min(buys[bi].qty, sells[si].qty)
		trade := &types.Trade{
			TakerOrder: buys[bi].order.ID,
			MakerOrder: sells[si].order.ID,
			Symbol:     buys[bi].order.Symbol,
			Side:       types.OrderSideBuy,
			Price:      sellPrice.String(),
			Quantity:   tradeQty.String(),
			Timestamp:  time.Now(),
		}
		trades = append(trades, trade)

		buys[bi].qty = buys[bi].qty.Sub(tradeQty)
		sells[si].qty = sells[si].qty.Sub(tradeQty)
		if buys[bi].qty.IsZero() {
			bi++
		}
		if sells[si].qty.IsZero() {
			si++
		}
	}

	return trades
}

// GetRounds 获取共识轮次历史
func (e *Engine) GetRounds(limit int) []*Round {
	e.mu.Lock()
	defer e.mu.Unlock()
	if limit <= 0 || limit > len(e.rounds) {
		limit = len(e.rounds)
	}
	result := make([]*Round, limit)
	copy(result, e.rounds[len(e.rounds)-limit:])
	return result
}
