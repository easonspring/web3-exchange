package engine

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/matching/order"
)

func mustDecimal(s string) decimal.Decimal {
	d, err := decimal.NewFromString(s)
	if err != nil {
		panic(err)
	}
	return d
}

func TestLimitOrderBuyMatch(t *testing.T) {
	var trades []*TradeResult
	e := New("BTCUSDT", func(tr *TradeResult) {
		trades = append(trades, tr)
	})
	ctx := context.Background()
	e.Start(ctx)
	defer e.Stop()

	sell := order.NewLimitOrder(1, 1, "BTCUSDT", order.Sell, mustDecimal("10000"), mustDecimal("1.0"))
	e.SubmitOrder(sell)
	e.Flush()

	buy := order.NewLimitOrder(2, 2, "BTCUSDT", order.Buy, mustDecimal("10001"), mustDecimal("1.0"))
	e.SubmitOrder(buy)
	e.Flush()

	if len(trades) != 1 {
		t.Fatalf("expected 1 trade, got %d", len(trades))
	}
	if trades[0].Price.String() != "10000" {
		t.Errorf("expected price 10000, got %s", trades[0].Price.String())
	}
	if trades[0].Quantity.String() != "1" {
		t.Errorf("expected qty 1, got %s", trades[0].Quantity.String())
	}
}

func TestLimitOrderNoCross(t *testing.T) {
	e := New("BTCUSDT", nil)
	ctx := context.Background()
	e.Start(ctx)
	defer e.Stop()

	buy := order.NewLimitOrder(1, 1, "BTCUSDT", order.Buy, mustDecimal("9000"), mustDecimal("1.0"))
	e.SubmitOrder(buy)
	e.Flush()

	snap := e.GetOrderBook()
	if len(snap.Bids) != 1 {
		t.Fatalf("expected 1 bid level, got %d", len(snap.Bids))
	}
}

func TestMarketOrder(t *testing.T) {
	var trades []*TradeResult
	e := New("BTCUSDT", func(tr *TradeResult) {
		trades = append(trades, tr)
	})
	ctx := context.Background()
	e.Start(ctx)
	defer e.Stop()

	for i := int64(0); i < 3; i++ {
		o := order.NewLimitOrder(100+i, 1, "BTCUSDT", order.Sell,
			mustDecimal("10000"), mustDecimal("1.0"))
		e.SubmitOrder(o)
	}
	e.Flush()

	buy := order.NewMarketOrder(200, 2, "BTCUSDT", order.Buy, mustDecimal("2.5"))
	e.SubmitOrder(buy)
	e.Flush()

	if len(trades) != 3 {
		t.Fatalf("expected 3 trades, got %d", len(trades))
	}
	totalQty := decimal.Zero
	for _, tr := range trades {
		totalQty = totalQty.Add(tr.Quantity)
	}
	if totalQty.String() != "2.5" {
		t.Errorf("expected total qty 2.5, got %s", totalQty.String())
	}
}

func TestIOC(t *testing.T) {
	var trades []*TradeResult
	e := New("BTCUSDT", func(tr *TradeResult) {
		trades = append(trades, tr)
	})
	ctx := context.Background()
	e.Start(ctx)
	defer e.Stop()

	sell := order.NewLimitOrder(1, 1, "BTCUSDT", order.Sell, mustDecimal("10000"), mustDecimal("1.0"))
	e.SubmitOrder(sell)
	e.Flush()

	ioc := order.NewLimitOrderIOC(2, 2, "BTCUSDT", order.Buy, mustDecimal("10001"), mustDecimal("2.0"))
	e.SubmitOrder(ioc)
	e.Flush()

	if len(trades) != 1 {
		t.Fatalf("expected 1 trade, got %d", len(trades))
	}
	if ioc.Status != order.Cancelled {
		t.Errorf("expected IOC order cancelled, got status %d", ioc.Status)
	}
}

func TestFOKPass(t *testing.T) {
	var trades []*TradeResult
	e := New("BTCUSDT", func(tr *TradeResult) {
		trades = append(trades, tr)
	})
	ctx := context.Background()
	e.Start(ctx)
	defer e.Stop()

	for i := int64(0); i < 3; i++ {
		o := order.NewLimitOrder(100+i, 1, "BTCUSDT", order.Sell,
			mustDecimal("10000"), mustDecimal("1.0"))
		e.SubmitOrder(o)
	}
	e.Flush()

	fok := order.NewLimitOrderFOK(200, 2, "BTCUSDT", order.Buy, mustDecimal("10001"), mustDecimal("3.0"))
	e.SubmitOrder(fok)
	e.Flush()

	if len(trades) != 3 {
		t.Fatalf("expected 3 trades, got %d", len(trades))
	}
	if fok.Status != order.Filled {
		t.Errorf("expected FOK order filled, got status %d", fok.Status)
	}
}

func TestFOKFail(t *testing.T) {
	e := New("BTCUSDT", nil)
	ctx := context.Background()
	e.Start(ctx)
	defer e.Stop()

	sell := order.NewLimitOrder(1, 1, "BTCUSDT", order.Sell, mustDecimal("10000"), mustDecimal("1.0"))
	e.SubmitOrder(sell)
	e.Flush()

	fok := order.NewLimitOrderFOK(2, 2, "BTCUSDT", order.Buy, mustDecimal("10001"), mustDecimal("2.0"))
	e.SubmitOrder(fok)
	e.Flush()

	if fok.Status != order.Cancelled {
		t.Errorf("expected FOK order cancelled, got status %d", fok.Status)
	}
}

func TestCancelOrder(t *testing.T) {
	e := New("BTCUSDT", nil)
	ctx := context.Background()
	e.Start(ctx)
	defer e.Stop()

	o := order.NewLimitOrder(1, 1, "BTCUSDT", order.Buy, mustDecimal("9000"), mustDecimal("1.0"))
	e.SubmitOrder(o)
	e.Flush()

	ok := e.CancelOrder(1)
	if !ok {
		t.Fatal("expected cancel success")
	}
	if o.Status != order.Cancelled {
		t.Errorf("expected cancelled, got %d", o.Status)
	}

	ok = e.CancelOrder(1)
	if ok {
		t.Error("expected cancel already-cancelled order to return false")
	}
}

func TestPriceTimePriority(t *testing.T) {
	var trades []*TradeResult
	e := New("BTCUSDT", func(tr *TradeResult) {
		trades = append(trades, tr)
	})
	ctx := context.Background()
	e.Start(ctx)
	defer e.Stop()

	s1 := order.NewLimitOrder(1, 1, "BTCUSDT", order.Sell, mustDecimal("10000"), mustDecimal("1.0"))
	s2 := order.NewLimitOrder(2, 1, "BTCUSDT", order.Sell, mustDecimal("10000"), mustDecimal("1.0"))
	s3 := order.NewLimitOrder(3, 1, "BTCUSDT", order.Sell, mustDecimal("9999"), mustDecimal("1.0"))
	e.SubmitOrder(s1)
	e.SubmitOrder(s2)
	e.SubmitOrder(s3)
	e.Flush()

	buy := order.NewMarketOrder(4, 2, "BTCUSDT", order.Buy, mustDecimal("2.5"))
	e.SubmitOrder(buy)
	e.Flush()

	if len(trades) != 3 {
		t.Fatalf("expected 3 trades, got %d", len(trades))
	}
	if trades[0].Price.String() != "9999" {
		t.Errorf("expected first trade at 9999 (best price first), got %s", trades[0].Price.String())
	}
	// 后两笔应为 10000
	for i := 1; i < len(trades); i++ {
		if trades[i].Price.String() != "10000" {
			t.Errorf("expected trade %d at 10000, got %s", i, trades[i].Price.String())
		}
	}
}
