// Package index Index Price 聚合器。
//
// Index Price 由多个外部数据源加权计算得出：
//   - 币安 权重 40%
//   - Coinbase 权重 30%
//   - Chainlink 权重 30%
//   去掉最高和最低后取加权平均
package index

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// Provider 价格数据源
type Provider struct {
	Name   string
	Weight decimal.Decimal
	Fetch  func(ctx context.Context, symbol string) (decimal.Decimal, error)
}

// Aggregator Index Price 聚合器
type Aggregator struct {
	mu        sync.RWMutex
	providers []Provider
	prices    map[string]*IndexPrice // symbol → 最新价格
	interval  time.Duration
}

// IndexPrice Index Price 数据
type IndexPrice struct {
	Symbol    string          `json:"symbol"`
	Price     decimal.Decimal `json:"price"`
	Sources   map[string]decimal.Decimal `json:"sources"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func NewAggregator(interval time.Duration) *Aggregator {
	return &Aggregator{
		providers: make([]Provider, 0),
		prices:    make(map[string]*IndexPrice),
		interval:  interval,
	}
}

// AddProvider 注册数据源
func (a *Aggregator) AddProvider(p Provider) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.providers = append(a.providers, p)
}

// GetIndexPrice 获取最新 Index Price
func (a *Aggregator) GetIndexPrice(ctx context.Context, symbol string) (decimal.Decimal, error) {
	a.mu.RLock()
	ip, ok := a.prices[symbol]
	a.mu.RUnlock()
	if ok && time.Since(ip.UpdatedAt) < a.interval*2 {
		return ip.Price, nil
	}
	return a.refresh(ctx, symbol)
}

// refresh 刷新 Index Price
func (a *Aggregator) refresh(ctx context.Context, symbol string) (decimal.Decimal, error) {
	a.mu.RLock()
	providers := make([]Provider, len(a.providers))
	copy(providers, a.providers)
	a.mu.RUnlock()

	type result struct {
		name  string
		price decimal.Decimal
		err   error
	}

	ch := make(chan result, len(providers))
	for _, p := range providers {
		go func(p Provider) {
			price, err := p.Fetch(ctx, symbol)
			ch <- result{p.Name, price, err}
		}(p)
	}

	prices := make(map[string]decimal.Decimal)
	var totalWeight decimal.Decimal

	for range providers {
		r := <-ch
		if r.err != nil {
			continue
		}
		prices[r.name] = r.price
	}

	if len(prices) == 0 {
		return decimal.Zero, ErrNoPriceData
	}

	// 去极值加权平均
	aggregated := weightedAverage(prices, providers, &totalWeight)

	ip := &IndexPrice{
		Symbol:    symbol,
		Price:     aggregated,
		Sources:   prices,
		UpdatedAt: time.Now(),
	}

	a.mu.Lock()
	a.prices[symbol] = ip
	a.mu.Unlock()

	return aggregated, nil
}

// weightedAverage 加权平均，去掉最高和最低
func weightedAverage(prices map[string]decimal.Decimal, providers []Provider, totalWeight *decimal.Decimal) decimal.Decimal {
	type pv struct {
		name   string
		price  decimal.Decimal
		weight decimal.Decimal
	}

	var list []pv
	for _, p := range providers {
		price, ok := prices[p.Name]
		if !ok {
			continue
		}
		list = append(list, pv{p.Name, price, p.Weight})
	}

	if len(list) <= 2 {
		// 不足 3 个源时直接加权平均
		var sum, wsum decimal.Decimal
		for _, v := range list {
			sum = sum.Add(v.price.Mul(v.weight))
			wsum = wsum.Add(v.weight)
		}
		if wsum.IsZero() {
			return decimal.Zero
		}
		return sum.Div(wsum)
	}

	// 去掉最高和最低
	sort.Slice(list, func(i, j int) bool {
		return list[i].price.LessThan(list[j].price)
	})
	list = list[1 : len(list)-1]

	var sum, wsum decimal.Decimal
	for _, v := range list {
		sum = sum.Add(v.price.Mul(v.weight))
		wsum = wsum.Add(v.weight)
	}
	if wsum.IsZero() {
		return decimal.Zero
	}
	return sum.Div(wsum).Round(int32(8))
}

// StartAutoRefresh 定时刷新
func (a *Aggregator) StartAutoRefresh(ctx context.Context, symbols []string) {
	ticker := time.NewTicker(a.interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				for _, symbol := range symbols {
					a.refresh(ctx, symbol)
				}
			}
		}
	}()
}
