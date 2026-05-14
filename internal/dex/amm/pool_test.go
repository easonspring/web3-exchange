package amm

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestCreatePool(t *testing.T) {
	mgr := NewPoolManager()
	pool, err := mgr.CreatePool("ETHUSDT", "ETH", "USDT", decimal.NewFromFloat(0.003))
	if err != nil {
		t.Fatal(err)
	}
	if pool.Symbol != "ETHUSDT" {
		t.Errorf("expected ETHUSDT, got %s", pool.Symbol)
	}
}

func TestAddLiquidity(t *testing.T) {
	mgr := NewPoolManager()
	pool, _ := mgr.CreatePool("ETHUSDT", "ETH", "USDT", decimal.NewFromFloat(0.003))

	lp, err := mgr.AddLiquidity(pool.ID, decimal.NewFromInt(10), decimal.NewFromInt(30000))
	if err != nil {
		t.Fatal(err)
	}

	_ = lp
	updated, _ := mgr.GetPool(pool.ID)
	if updated.ReserveA.String() != "10" {
		t.Errorf("expected reserveA 10, got %s", updated.ReserveA.String())
	}
	if updated.ReserveB.String() != "30000" {
		t.Errorf("expected reserveB 30000, got %s", updated.ReserveB.String())
	}
}

func TestSwap(t *testing.T) {
	mgr := NewPoolManager()
	pool, _ := mgr.CreatePool("ETHUSDT", "ETH", "USDT", decimal.NewFromFloat(0.003))
	mgr.AddLiquidity(pool.ID, decimal.NewFromInt(100), decimal.NewFromInt(200000))

	// 用 1 ETH 换 USDT
	output, err := mgr.Swap(pool.ID, "ETH", "USDT", decimal.NewFromInt(1), decimal.Zero)
	if err != nil {
		t.Fatal(err)
	}
	if output.IsNegative() {
		t.Errorf("expected positive output, got %s", output.String())
	}

	// 验证 k 守恒
	pool2, _ := mgr.GetPool(pool.ID)
	k1 := decimal.NewFromInt(100).Mul(decimal.NewFromInt(200000))
	k2 := pool2.ReserveA.Mul(pool2.ReserveB)
	if k2.LessThan(k1) {
		t.Errorf("k should not decrease: before=%s after=%s", k1.String(), k2.String())
	}
}

func TestRemoveLiquidity(t *testing.T) {
	mgr := NewPoolManager()
	pool, _ := mgr.CreatePool("ETHUSDT", "ETH", "USDT", decimal.NewFromFloat(0.003))
	lp, _ := mgr.AddLiquidity(pool.ID, decimal.NewFromInt(10), decimal.NewFromInt(30000))

	a, b, err := mgr.RemoveLiquidity(pool.ID, lp)
	if err != nil {
		t.Fatal(err)
	}
	if a.String() != "10" {
		t.Errorf("expected amountA 10, got %s", a.String())
	}
	if b.String() != "30000" {
		t.Errorf("expected amountB 30000, got %s", b.String())
	}
}

func TestSlippageProtection(t *testing.T) {
	mgr := NewPoolManager()
	pool, _ := mgr.CreatePool("ETHUSDT", "ETH", "USDT", decimal.NewFromFloat(0.003))
	mgr.AddLiquidity(pool.ID, decimal.NewFromInt(100), decimal.NewFromInt(200000))

	// 设置过高滑点保护应当失败
	_, err := mgr.Swap(pool.ID, "ETH", "USDT", decimal.NewFromInt(1), decimal.NewFromInt(500000))
	if err == nil {
		t.Fatal("expected slippage error")
	}
}
