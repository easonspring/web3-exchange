package consensus

import (
	"context"
	"testing"
	"time"

	"github.com/easonspring/web3-exchange/internal/common/types"
)

func TestDeterministicMatch(t *testing.T) {
	rounds := 0
	e := NewEngine(10, time.Hour, func(ctx context.Context, round *Round) error {
		rounds++
		return nil
	})

	now := time.Now()
	orders := []*types.Order{
		{ID: 1, UserID: 1, Symbol: "BTCUSDT", Side: types.OrderSideBuy, Price: "50000", Quantity: "1", CreatedAt: now},
		{ID: 2, UserID: 2, Symbol: "BTCUSDT", Side: types.OrderSideSell, Price: "49000", Quantity: "1", CreatedAt: now},
	}

	for _, o := range orders {
		e.SubmitOrder(context.Background(), o)
	}
	e.Flush(context.Background())

	if rounds != 1 {
		t.Fatalf("expected 1 round, got %d", rounds)
	}

	r := e.GetRounds(1)
	if len(r) != 1 {
		t.Fatal("expected 1 round")
	}
	if len(r[0].Trades) != 1 {
		t.Fatalf("expected 1 trade, got %d", len(r[0].Trades))
	}
	if r[0].Trades[0].Price != "49000" {
		t.Errorf("expected price 49000 (sell price), got %s", r[0].Trades[0].Price)
	}
}

func TestNoMatchWhenPriceNotCross(t *testing.T) {
	e := NewEngine(10, time.Hour, nil)
	now := time.Now()
	orders := []*types.Order{
		{ID: 1, UserID: 1, Symbol: "BTCUSDT", Side: types.OrderSideBuy, Price: "48000", Quantity: "1", CreatedAt: now},
		{ID: 2, UserID: 2, Symbol: "BTCUSDT", Side: types.OrderSideSell, Price: "49000", Quantity: "1", CreatedAt: now},
	}

	for _, o := range orders {
		e.SubmitOrder(context.Background(), o)
	}
	e.Flush(context.Background())

	r := e.GetRounds(1)
	if len(r[0].Trades) != 0 {
		t.Errorf("expected 0 trades (buy 48000 < sell 49000), got %d", len(r[0].Trades))
	}
}

func TestMultipleOrdersMatch(t *testing.T) {
	e := NewEngine(10, time.Hour, nil)
	now := time.Now()
	orders := []*types.Order{
		{ID: 1, UserID: 1, Symbol: "BTCUSDT", Side: types.OrderSideBuy, Price: "50000", Quantity: "2", CreatedAt: now},
		{ID: 2, UserID: 2, Symbol: "BTCUSDT", Side: types.OrderSideSell, Price: "49000", Quantity: "1", CreatedAt: now},
		{ID: 3, UserID: 3, Symbol: "BTCUSDT", Side: types.OrderSideSell, Price: "50000", Quantity: "0.5", CreatedAt: now},
	}

	for _, o := range orders {
		e.SubmitOrder(context.Background(), o)
	}
	e.Flush(context.Background())

	r := e.GetRounds(1)
	if len(r[0].Trades) != 2 {
		t.Fatalf("expected 2 trades, got %d", len(r[0].Trades))
	}

	if len(r[0].Trades) != 2 {
		t.Fatalf("expected 2 trades still, got %d", len(r[0].Trades))
	}
}

func TestAutoRoundBySize(t *testing.T) {
	rounds := 0
	e := NewEngine(3, time.Hour, func(ctx context.Context, round *Round) error {
		rounds++
		return nil
	})

	now := time.Now()
	for i := 0; i < 3; i++ {
		e.SubmitOrder(context.Background(), &types.Order{
			ID: int64(i + 1), UserID: 1, Symbol: "BTCUSDT",
			Side: types.OrderSideBuy, Price: "50000", Quantity: "1", CreatedAt: now,
		})
	}
	// 100ms 等待异步处理
	time.Sleep(100 * time.Millisecond)

	if rounds != 1 {
		t.Errorf("expected 1 auto-round by batch size, got %d", rounds)
	}
}
