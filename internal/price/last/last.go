// Package last Last Price 追踪器。
//
// Last Price = 最新成交价，用于订单簿 UI 显示和市场数据推送。
package last

import (
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// Tracker Last Price 追踪器
type Tracker struct {
	mu      sync.RWMutex
	prices  map[string]*PriceTick
	history map[string][]*PriceTick
	maxHist int
}

// PriceTick 价格快照
type PriceTick struct {
	Symbol    string          `json:"symbol"`
	Price     decimal.Decimal `json:"price"`
	Volume    decimal.Decimal `json:"volume"`
	Timestamp int64           `json:"timestamp"`
}

func NewTracker(maxHistory int) *Tracker {
	return &Tracker{
		prices:  make(map[string]*PriceTick),
		history: make(map[string][]*PriceTick),
		maxHist: maxHistory,
	}
}

// Record 记录一笔成交价
func (t *Tracker) Record(symbol string, price, volume decimal.Decimal) {
	tick := &PriceTick{
		Symbol:    symbol,
		Price:     price,
		Volume:    volume,
		Timestamp: time.Now().UnixMilli(),
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	t.prices[symbol] = tick
	t.history[symbol] = append(t.history[symbol], tick)

	// 裁剪历史
	if len(t.history[symbol]) > t.maxHist {
		t.history[symbol] = t.history[symbol][len(t.history[symbol])-t.maxHist:]
	}
}

// GetLastPrice 获取最新成交价
func (t *Tracker) GetLastPrice(symbol string) (decimal.Decimal, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	tick, ok := t.prices[symbol]
	if !ok {
		return decimal.Zero, false
	}
	return tick.Price, true
}

// GetHistory 获取历史价格
func (t *Tracker) GetHistory(symbol string, limit int) []*PriceTick {
	t.mu.RLock()
	defer t.mu.RUnlock()
	h := t.history[symbol]
	if limit <= 0 || limit > len(h) {
		limit = len(h)
	}
	result := make([]*PriceTick, limit)
	copy(result, h[len(h)-limit:])
	return result
}
