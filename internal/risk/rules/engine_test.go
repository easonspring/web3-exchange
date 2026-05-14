package rules

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
)

func TestOrderVolumeRule(t *testing.T) {
	e := NewEngine()
	e.AddRule(&Rule{
		Name: "max_order_quantity", Type: RuleOrderVolume, Enabled: true, Priority: 1,
		Params: map[string]interface{}{"max_quantity": "10"},
	})

	result := e.CheckOrder(context.Background(), 1, "BTCUSDT", "buy", decimal.NewFromInt(100), decimal.NewFromInt(5))
	if !result.Passed {
		t.Fatal("expected 5qty to pass max 10")
	}

	result = e.CheckOrder(context.Background(), 1, "BTCUSDT", "buy", decimal.NewFromInt(100), decimal.NewFromInt(20))
	if result.Passed {
		t.Fatal("expected 20qty to be rejected")
	}
}

func TestOrderRateRule(t *testing.T) {
	e := NewEngine()
	e.AddRule(&Rule{
		Name: "rate_limit", Type: RuleOrderRate, Enabled: true, Priority: 2,
		Params: map[string]interface{}{"max_count": float64(3), "window_seconds": float64(1)},
	})

	ctx := context.Background()
	// 前 3 次应通过
	for i := 0; i < 3; i++ {
		r := e.CheckOrder(ctx, 1, "BTCUSDT", "buy", decimal.NewFromInt(100), decimal.NewFromInt(1))
		if !r.Passed {
			t.Fatalf("order %d should pass rate limit", i+1)
		}
	}

	// 第 4 次应拒绝
	r := e.CheckOrder(ctx, 1, "BTCUSDT", "buy", decimal.NewFromInt(100), decimal.NewFromInt(1))
	if r.Passed {
		t.Fatal("4th order should be rate limited")
	}
}

func TestWithdrawLimitRule(t *testing.T) {
	e := NewEngine()
	e.AddRule(&Rule{
		Name: "withdraw_limit", Type: RuleWithdrawLimit, Enabled: true, Priority: 1,
		Params: map[string]interface{}{"max_amount": "50000"},
	})

	result := e.CheckWithdraw(context.Background(), 1, "USDT", "1000")
	if !result.Passed {
		t.Fatal("1000 USDT withdraw should pass 50000 limit")
	}

	result = e.CheckWithdraw(context.Background(), 1, "USDT", "100000")
	if result.Passed {
		t.Fatal("100000 USDT withdraw should be rejected")
	}
	if result.Action != ActionManualReview {
		t.Errorf("expected manual_review action, got %s", result.Action)
	}
}

func TestRiskEvents(t *testing.T) {
	e := NewEngine()
	e.AddRule(&Rule{
		Name: "max_qty", Type: RuleOrderVolume, Enabled: true, Priority: 1,
		Params: map[string]interface{}{"max_quantity": "1"},
	})

	e.CheckOrder(context.Background(), 1, "BTCUSDT", "buy", decimal.NewFromInt(100), decimal.NewFromInt(10))
	e.CheckOrder(context.Background(), 2, "BTCUSDT", "buy", decimal.NewFromInt(100), decimal.NewFromInt(10))

	events := e.GetEvents(1, 10)
	if len(events) != 1 {
		t.Fatalf("expected 1 event for user 1, got %d", len(events))
	}
	if events[0].UserID != 1 {
		t.Errorf("expected user 1, got %d", events[0].UserID)
	}
}
