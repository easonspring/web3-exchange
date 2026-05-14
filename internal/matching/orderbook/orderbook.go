// Package orderbook 内存订单簿。
//
// 数据结构：
//   - Bids：买单，价格降序排列（最高价优先）
//   - Asks：卖单，价格升序排列（最低价优先）
//   - 每个价格档位内部 FIFO 队列（时间优先）
//   - priceMap：O(1) 定位价格档位
package orderbook

import (
	"sort"
	"sync"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/matching/order"
)

// OrderBook 线程安全的订单簿
type OrderBook struct {
	mu       sync.RWMutex
	Symbol   string
	bids     []*order.PriceLevel // 买单，降序
	asks     []*order.PriceLevel // 卖单，升序
	priceMap map[string]*order.PriceLevel
	seqNum   uint64
}

func New(symbol string) *OrderBook {
	return &OrderBook{
		Symbol:   symbol,
		bids:     make([]*order.PriceLevel, 0),
		asks:     make([]*order.PriceLevel, 0),
		priceMap: make(map[string]*order.PriceLevel),
	}
}

// AddOrder 添加订单到订单簿
func (ob *OrderBook) AddOrder(o *order.Order) {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	priceKey := o.Price.String()
	pl, exists := ob.priceMap[priceKey]
	if !exists {
		pl = order.NewPriceLevel(o.Price)
		ob.priceMap[priceKey] = pl

		if o.IsBuy() {
			ob.bids = insertSorted(ob.bids, pl, false) // bids 降序
		} else {
			ob.asks = insertSorted(ob.asks, pl, true)  // asks 升序
		}
	}
	pl.Append(o)
	ob.seqNum++
}

// RemoveOrder 从订单簿移除订单
func (ob *OrderBook) RemoveOrder(o *order.Order) {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	priceKey := o.Price.String()
	pl, exists := ob.priceMap[priceKey]
	if !exists {
		return
	}

	for i, ord := range pl.Orders {
		if ord.ID == o.ID {
			pl.Total = pl.Total.Sub(ord.RemainQty)
			pl.Orders = append(pl.Orders[:i], pl.Orders[i+1:]...)
			break
		}
	}

	if pl.Len() == 0 {
		delete(ob.priceMap, priceKey)
		if o.IsBuy() {
			ob.bids = removeLevel(ob.bids, priceKey)
		} else {
			ob.asks = removeLevel(ob.asks, priceKey)
		}
	}
	ob.seqNum++
}

// GetBestBid 最优买单（最高价）
func (ob *OrderBook) GetBestBid() *order.PriceLevel {
	ob.mu.RLock()
	defer ob.mu.RUnlock()
	if len(ob.bids) == 0 {
		return nil
	}
	return ob.bids[0]
}

// GetBestAsk 最优卖单（最低价）
func (ob *OrderBook) GetBestAsk() *order.PriceLevel {
	ob.mu.RLock()
	defer ob.mu.RUnlock()
	if len(ob.asks) == 0 {
		return nil
	}
	return ob.asks[0]
}

// GetBids 获取买单快照（深度拷贝价格档位）
func (ob *OrderBook) GetBids() []*order.PriceLevel {
	ob.mu.RLock()
	defer ob.mu.RUnlock()
	result := make([]*order.PriceLevel, len(ob.bids))
	for i, pl := range ob.bids {
		result[i] = &order.PriceLevel{
			Price: pl.Price,
			Total: pl.Total,
		}
	}
	return result
}

// GetAsks 获取卖单快照
func (ob *OrderBook) GetAsks() []*order.PriceLevel {
	ob.mu.RLock()
	defer ob.mu.RUnlock()
	result := make([]*order.PriceLevel, len(ob.asks))
	for i, pl := range ob.asks {
		result[i] = &order.PriceLevel{
			Price: pl.Price,
			Total: pl.Total,
		}
	}
	return result
}

// HasCross 检查是否存在交叉价格（新买单 >= 最低卖价 或 新卖单 <= 最高买价）
func (ob *OrderBook) HasCross(side order.Side, price decimal.Decimal) bool {
	ob.mu.RLock()
	defer ob.mu.RUnlock()

	if side == order.Buy {
		if len(ob.asks) == 0 {
			return false
		}
		return price.GreaterThanOrEqual(ob.asks[0].Price)
	}
	if len(ob.bids) == 0 {
		return false
	}
	return price.LessThanOrEqual(ob.bids[0].Price)
}

// Snapshot 获取订单簿快照（用于外部查询）
func (ob *OrderBook) Snapshot() *Snapshot {
	ob.mu.RLock()
	defer ob.mu.RUnlock()

	snap := &Snapshot{
		Symbol: ob.Symbol,
		Bids:   make([]Level, 0, len(ob.bids)),
		Asks:   make([]Level, 0, len(ob.asks)),
		SeqNum: ob.seqNum,
	}
	for _, pl := range ob.bids {
		snap.Bids = append(snap.Bids, Level{
			Price:    pl.Price.String(),
			Quantity: pl.Total.String(),
			OrderNum: pl.Len(),
		})
	}
	for _, pl := range ob.asks {
		snap.Asks = append(snap.Asks, Level{
			Price:    pl.Price.String(),
			Quantity: pl.Total.String(),
			OrderNum: pl.Len(),
		})
	}
	return snap
}

type Snapshot struct {
	Symbol string  `json:"symbol"`
	Bids   []Level `json:"bids"`
	Asks   []Level `json:"asks"`
	SeqNum uint64  `json:"sequence"`
}

type Level struct {
	Price    string `json:"price"`
	Quantity string `json:"quantity"`
	OrderNum int    `json:"order_num"`
}

// insertSorted 将价格档位插入有序切片
func insertSorted(levels []*order.PriceLevel, pl *order.PriceLevel, asc bool) []*order.PriceLevel {
	idx := sort.Search(len(levels), func(i int) bool {
		if asc {
			return levels[i].Price.GreaterThanOrEqual(pl.Price)
		}
		return levels[i].Price.LessThanOrEqual(pl.Price)
	})
	levels = append(levels, nil)
	copy(levels[idx+1:], levels[idx:])
	levels[idx] = pl
	return levels
}

// removeLevel 按价格键移除档位
func removeLevel(levels []*order.PriceLevel, priceKey string) []*order.PriceLevel {
	for i, pl := range levels {
		if pl.Price.String() == priceKey {
			return append(levels[:i], levels[i+1:]...)
		}
	}
	return levels
}
