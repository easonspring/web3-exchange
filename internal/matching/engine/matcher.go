package engine

import (
	"github.com/easonspring/web3-exchange/internal/matching/order"
	"github.com/easonspring/web3-exchange/internal/matching/orderbook"
	"github.com/shopspring/decimal"
)

// Matcher 撮合算法实现
type Matcher struct {
	Symbol    string
	OrderBook *orderbook.OrderBook
	onTrade   TradeCallback
}

func newMatcher(symbol string, ob *orderbook.OrderBook, onTrade TradeCallback) *Matcher {
	return &Matcher{Symbol: symbol, OrderBook: ob, onTrade: onTrade}
}

// Match 执行撮合，未成交限价单进入订单簿
func (m *Matcher) Match(o *order.Order) *MatchResult {
	return m.match(o, true)
}

// MatchWithoutBook 执行撮合，但不将剩余订单挂入订单簿（IOC 使用）
func (m *Matcher) MatchWithoutBook(o *order.Order) *MatchResult {
	return m.match(o, false)
}

func (m *Matcher) match(o *order.Order, addToBook bool) *MatchResult {
	result := &MatchResult{
		TakerOrder: o,
		Trades:     make([]*TradeResult, 0),
		RemainQty:  o.RemainQty,
	}

	switch o.Type {
	case order.Limit:
		m.matchLimit(o, result)
	case order.Market:
		m.matchMarket(o, result)
	}

	if o.Type == order.Limit && !o.IsFilled() && addToBook {
		m.OrderBook.AddOrder(o)
		result.RemainQty = o.RemainQty
	}

	return result
}

// matchLimit 限价单：与对手盘交叉价格撮合
func (m *Matcher) matchLimit(o *order.Order, result *MatchResult) {
	for !o.IsFilled() {
		var maker *order.PriceLevel
		if o.IsBuy() {
			maker = m.OrderBook.GetBestAsk()
		} else {
			maker = m.OrderBook.GetBestBid()
		}
		if maker == nil {
			break
		}
		if o.IsBuy() && o.Price.LessThan(maker.Price) {
			break
		}
		if !o.IsBuy() && o.Price.GreaterThan(maker.Price) {
			break
		}
		m.matchLevel(o, maker, result)
	}
}

// matchMarket 市价单：逐档吃掉对手盘
func (m *Matcher) matchMarket(o *order.Order, result *MatchResult) {
	for !o.IsFilled() {
		var maker *order.PriceLevel
		if o.IsBuy() {
			maker = m.OrderBook.GetBestAsk()
		} else {
			maker = m.OrderBook.GetBestBid()
		}
		if maker == nil {
			break
		}
		m.matchLevel(o, maker, result)
	}
	if !o.IsFilled() {
		o.Status = order.Cancelled
	}
}

// matchLevel 与一个价格档位逐笔撮合（FIFO 时间优先）
func (m *Matcher) matchLevel(taker *order.Order, level *order.PriceLevel, result *MatchResult) {
	for !taker.IsFilled() {
		maker := level.PeekHead()
		if maker == nil {
			break
		}
		if taker.Type == order.Limit {
			if (taker.IsBuy() && maker.Price.GreaterThan(taker.Price)) ||
				(!taker.IsBuy() && maker.Price.LessThan(taker.Price)) {
				return
			}
		}

		tradeQty := decimal.Min(taker.RemainQty, maker.RemainQty)
		m.OrderBook.RemoveOrder(maker)
		taker.Fill(tradeQty)
		maker.Fill(tradeQty)

		trade := &TradeResult{
			TakerOrderID: taker.ID,
			MakerOrderID: maker.ID,
			Symbol:       m.Symbol,
			Side:         taker.Side,
			Price:        level.Price,
			Quantity:     tradeQty,
			TakerFee:     calcFee(tradeQty, level.Price, true),
			MakerFee:     calcFee(tradeQty, level.Price, false),
		}
		result.Trades = append(result.Trades, trade)
		if m.onTrade != nil {
			m.onTrade(trade)
		}

		if !maker.IsFilled() {
			m.OrderBook.AddOrder(maker)
		} else {
			result.RemovedOrder = append(result.RemovedOrder, maker)
		}
	}
}
