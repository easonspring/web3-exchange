// Package engine 撮合引擎核心。
//
// 订单类型支持：Limit / Market / IOC / FOK
// 撮合原则：价格优先、时间优先（FIFO）
// 架构：每个交易对一个 goroutine，channel 驱动
package engine

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/matching/order"
	"github.com/easonspring/web3-exchange/internal/matching/orderbook"
)

// TradeResult 单笔成交
type TradeResult struct {
	TakerOrderID  int64
	MakerOrderID  int64
	Symbol        string
	Side          order.Side
	Price         decimal.Decimal
	Quantity      decimal.Decimal
	TakerFee      decimal.Decimal
	MakerFee      decimal.Decimal
}

// MatchResult 撮合结果
type MatchResult struct {
	Trades       []*TradeResult
	TakerOrder   *order.Order
	RemovedOrder []*order.Order
	RemainQty    decimal.Decimal
}

// TradeCallback 成交回调
type TradeCallback func(trade *TradeResult)

// Engine 撮合引擎
type Engine struct {
	Symbol    string
	orderBook *orderbook.OrderBook
	matcher   *Matcher

	orderChan  chan *order.Order
	cancelChan chan cancelReq
	done       chan struct{}
	running    atomic.Bool
	wg         sync.WaitGroup

	orderIndex sync.Map // orderID → *order.Order
	seqNum     atomic.Int64
	onTrade    TradeCallback

	inflight sync.WaitGroup
}

type cancelReq struct {
	orderID int64
	done    chan bool
}

// New 创建撮合引擎
func New(symbol string, onTrade TradeCallback) *Engine {
	e := &Engine{
		Symbol:     symbol,
		orderBook:  orderbook.New(symbol),
		orderChan:  make(chan *order.Order, 10000),
		cancelChan: make(chan cancelReq, 1000),
		done:       make(chan struct{}),
		onTrade:    onTrade,
	}
	e.matcher = newMatcher(symbol, e.orderBook, onTrade)
	return e
}

func (e *Engine) Start(ctx context.Context) {
	if e.running.Load() {
		return
	}
	e.running.Store(true)
	e.wg.Add(1)
	go e.loop(ctx)
}

func (e *Engine) Stop() {
	if !e.running.Load() {
		return
	}
	e.running.Store(false)
	close(e.done)
	e.wg.Wait()
}

func (e *Engine) SubmitOrder(o *order.Order) error {
	if !e.running.Load() {
		return ErrEngineStopped
	}
	e.inflight.Add(1)
	e.orderChan <- o
	return nil
}

func (e *Engine) CancelOrder(orderID int64) bool {
	req := cancelReq{orderID: orderID, done: make(chan bool, 1)}
	e.cancelChan <- req
	return <-req.done
}

func (e *Engine) GetOrderBook() *orderbook.Snapshot {
	return e.orderBook.Snapshot()
}

// Flush 等待所有已提交订单处理完成（测试同步）
func (e *Engine) Flush() {
	e.inflight.Wait()
}

func (e *Engine) NextOrderID() int64 {
	return e.seqNum.Add(1)
}

func (e *Engine) loop(ctx context.Context) {
	defer e.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case <-e.done:
			return
		case o := <-e.orderChan:
			e.processOrder(o)
			e.inflight.Done()
		case req := <-e.cancelChan:
			req.done <- e.cancel(req.orderID)
		}
	}
}

func (e *Engine) processOrder(o *order.Order) {
	o.Status = order.Open
	e.orderIndex.Store(o.ID, o)

	switch o.Type {
	case order.FOK:
		e.processFOK(o)
	case order.IOC:
		e.processIOC(o)
	default:
		e.matcher.Match(o)
	}
}

// processFOK FOK 订单：先检查可成交总量，不够则全部取消
func (e *Engine) processFOK(o *order.Order) {
	if !e.canFillFOK(o) {
		o.Status = order.Cancelled
		return
	}
	o.Type = order.Limit
	e.matcher.Match(o)
}

// processIOC IOC 订单：尝试成交，剩余部分直接取消
func (e *Engine) processIOC(o *order.Order) {
	o.Type = order.Limit
	e.matcher.MatchWithoutBook(o)
	o.Type = order.IOC
	if !o.IsFilled() {
		o.Status = order.Cancelled
	}
}

// canFillFOK 预检查 FOK 能否全部成交
func (e *Engine) canFillFOK(o *order.Order) bool {
	need := o.RemainQty
	var have decimal.Decimal
	if o.IsBuy() {
		for _, pl := range e.orderBook.GetAsks() {
			have = have.Add(pl.Total)
			if have.GreaterThanOrEqual(need) {
				return true
			}
		}
	} else {
		for _, pl := range e.orderBook.GetBids() {
			have = have.Add(pl.Total)
			if have.GreaterThanOrEqual(need) {
				return true
			}
		}
	}
	return have.GreaterThanOrEqual(need)
}

// cancel 取消订单
func (e *Engine) cancel(orderID int64) bool {
	val, ok := e.orderIndex.Load(orderID)
	if !ok {
		return false
	}
	o := val.(*order.Order)
	if o.IsFilled() {
		return false
	}
	o.Status = order.Cancelled
	e.orderBook.RemoveOrder(o)
	e.orderIndex.Delete(orderID)
	return true
}

// calcFee 计算手续费
func calcFee(qty, price decimal.Decimal, isTaker bool) decimal.Decimal {
	rate := decimal.NewFromFloat(0.001)
	if !isTaker {
		rate = decimal.NewFromFloat(0.0005)
	}
	return qty.Mul(price).Mul(rate)
}
