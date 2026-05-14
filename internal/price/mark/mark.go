// Package mark Mark Price 计算。
//
// Mark Price = Index Price + 资金费率影响
// 用于清算判断和未实现盈亏计算，防止操纵。
package mark

import (
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// Calculator Mark Price 计算器
type Calculator struct {
	mu              sync.RWMutex
	markPrices      map[string]*MarkPrice
	maxFundingImpact decimal.Decimal // 资金费率最大影响比例
}

// MarkPrice Mark Price 数据
type MarkPrice struct {
	Symbol      string          `json:"symbol"`
	IndexPrice  decimal.Decimal `json:"index_price"`
	MarkPrice   decimal.Decimal `json:"mark_price"`
	FundingRate decimal.Decimal `json:"funding_rate"`
	Timestamp   int64           `json:"timestamp"`
}

func NewCalculator() *Calculator {
	return &Calculator{
		markPrices:       make(map[string]*MarkPrice),
		maxFundingImpact: decimal.NewFromFloat(0.05), // 最大 5% 影响
	}
}

// Calculate 计算 Mark Price
// mark = index * (1 + clamp(funding_rate, -max, +max))
func (c *Calculator) Calculate(symbol string, indexPrice, fundingRate decimal.Decimal) *MarkPrice {
	// 限制资金费率影响范围
	impact := fundingRate
	if impact.GreaterThan(c.maxFundingImpact) {
		impact = c.maxFundingImpact
	}
	if impact.LessThan(c.maxFundingImpact.Neg()) {
		impact = c.maxFundingImpact.Neg()
	}

	markPrice := indexPrice.Mul(decimal.NewFromInt(1).Add(impact)).Round(8)

	mp := &MarkPrice{
		Symbol:      symbol,
		IndexPrice:  indexPrice,
		MarkPrice:   markPrice,
		FundingRate: fundingRate,
		Timestamp:   time.Now().UnixMilli(),
	}

	c.mu.Lock()
	c.markPrices[symbol] = mp
	c.mu.Unlock()

	return mp
}

// Get 获取最新 Mark Price
func (c *Calculator) Get(symbol string) (*MarkPrice, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	mp, ok := c.markPrices[symbol]
	return mp, ok
}
