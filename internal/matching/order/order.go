// Package order 订单领域模型。
package order

import (
	"time"

	"github.com/shopspring/decimal"
)

type Side int8

const (
	Buy  Side = 1
	Sell Side = -1
)

type Type int8

const (
	Limit  Type = 1
	Market Type = 2
	Stop   Type = 3
	IOC    Type = 4 // Immediate-or-Cancel
	FOK    Type = 5 // Fill-or-Kill
)

type Status int8

const (
	Pending   Status = 0
	Open      Status = 1
	Filled    Status = 2
	Partial   Status = 3
	Cancelled Status = 4
	Rejected  Status = 5
)

// Order 内存订单，使用 decimal 做精确计算
type Order struct {
	ID         int64
	UserID     int64
	Symbol     string
	Side       Side
	Type       Type
	Price      decimal.Decimal
	Quantity   decimal.Decimal
	FilledQty  decimal.Decimal
	RemainQty  decimal.Decimal
	Status     Status
	AccountType int8
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func NewLimitOrder(id, userID int64, symbol string, side Side, price, qty decimal.Decimal) *Order {
	return &Order{
		ID:        id,
		UserID:    userID,
		Symbol:    symbol,
		Side:      side,
		Type:      Limit,
		Price:     price,
		Quantity:  qty,
		RemainQty: qty,
		Status:    Pending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func NewMarketOrder(id, userID int64, symbol string, side Side, qty decimal.Decimal) *Order {
	return &Order{
		ID:        id,
		UserID:    userID,
		Symbol:    symbol,
		Side:      side,
		Type:      Market,
		Price:     decimal.Zero,
		Quantity:  qty,
		RemainQty: qty,
		Status:    Pending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func NewLimitOrderIOC(id, userID int64, symbol string, side Side, price, qty decimal.Decimal) *Order {
	return &Order{
		ID: id, UserID: userID, Symbol: symbol, Side: side,
		Type: IOC, Price: price, Quantity: qty,
		RemainQty: qty, Status: Pending, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}

func NewLimitOrderFOK(id, userID int64, symbol string, side Side, price, qty decimal.Decimal) *Order {
	return &Order{
		ID: id, UserID: userID, Symbol: symbol, Side: side,
		Type: FOK, Price: price, Quantity: qty,
		RemainQty: qty, Status: Pending, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}

func (o *Order) IsFilled() bool  { return o.RemainQty.IsZero() }
func (o *Order) IsBuy() bool     { return o.Side == Buy }
func (o *Order) IsMarket() bool  { return o.Type == Market }

// Fill 部分成交，返回本次成交数量
func (o *Order) Fill(qty decimal.Decimal) decimal.Decimal {
	if qty.GreaterThan(o.RemainQty) {
		qty = o.RemainQty
	}
	o.FilledQty = o.FilledQty.Add(qty)
	o.RemainQty = o.RemainQty.Sub(qty)
	o.UpdatedAt = time.Now()

	if o.RemainQty.IsZero() {
		o.Status = Filled
	} else {
		o.Status = Partial
	}
	return qty
}

// PriceLevel 价格档位，包含该价位所有订单的 FIFO 队列
type PriceLevel struct {
	Price  decimal.Decimal
	Orders []*Order
	Total  decimal.Decimal // 该价位总挂单量
}

func NewPriceLevel(price decimal.Decimal) *PriceLevel {
	return &PriceLevel{
		Price:  price,
		Orders: make([]*Order, 0),
		Total:  decimal.Zero,
	}
}

func (pl *PriceLevel) Append(o *Order) {
	pl.Orders = append(pl.Orders, o)
	pl.Total = pl.Total.Add(o.RemainQty)
}

// PopHead 弹出队列头部订单（FIFO）
func (pl *PriceLevel) PopHead() *Order {
	if len(pl.Orders) == 0 {
		return nil
	}
	o := pl.Orders[0]
	pl.Orders = pl.Orders[1:]
	pl.Total = pl.Total.Sub(o.RemainQty)
	return o
}

// PeekHead 查看队列头部订单不移除
func (pl *PriceLevel) PeekHead() *Order {
	if len(pl.Orders) == 0 {
		return nil
	}
	return pl.Orders[0]
}

func (pl *PriceLevel) Len() int { return len(pl.Orders) }
