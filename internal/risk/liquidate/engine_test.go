package liquidate

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
)

type mockFetcher struct {
	positions []*Position
}

func (m *mockFetcher) GetPositions(ctx context.Context, userID int64) ([]*Position, error) {
	return m.positions, nil
}

func (m *mockFetcher) GetAllPositions(ctx context.Context) ([]*Position, error) {
	return m.positions, nil
}

type mockPlacer struct{}

func (m *mockPlacer) PlaceLiquidationOrder(ctx context.Context, userID int64, symbol, side string, quantity, price decimal.Decimal) (string, error) {
	return "liq_order_1", nil
}

func TestNoLiquidation(t *testing.T) {
	fetcher := &mockFetcher{positions: []*Position{
		{UserID: 1, Symbol: "BTCUSDT", Side: "long", Size: decimal.NewFromInt(1), EntryPrice: decimal.NewFromInt(50000), Leverage: decimal.NewFromInt(10)},
	}}
	placer := &mockPlacer{}
	engine := NewEngine(decimal.NewFromFloat(0.005), fetcher, placer)

	// Mark Price = 48000, 没有触发强平 (破产价 50000 * (1-0.1) = 45000)
	result, _ := engine.CheckAndLiquidate(context.Background(), 1, decimal.NewFromInt(48000))
	if result.Status != "no_action" {
		t.Errorf("expected no_action, got %s", result.Status)
	}
}

func TestFullLiquidation(t *testing.T) {
	fetcher := &mockFetcher{positions: []*Position{
		{UserID: 1, Symbol: "BTCUSDT", Side: "long", Size: decimal.NewFromInt(1), EntryPrice: decimal.NewFromInt(50000), Leverage: decimal.NewFromInt(10)},
	}}
	placer := &mockPlacer{}
	engine := NewEngine(decimal.NewFromFloat(0.005), fetcher, placer)

	// Mark Price = 44000, 低于破产价 45000 → 应触发强平
	result, _ := engine.CheckAndLiquidate(context.Background(), 1, decimal.NewFromInt(44000))
	if result.Status != "full_liquidation" {
		t.Errorf("expected full_liquidation, got %s", result.Status)
	}
	if !result.Size.Equal(decimal.NewFromInt(1)) {
		t.Errorf("expected size 1, got %s", result.Size.String())
	}
}

func TestShortLiquidation(t *testing.T) {
	fetcher := &mockFetcher{positions: []*Position{
		{UserID: 1, Symbol: "BTCUSDT", Side: "short", Size: decimal.NewFromInt(10), EntryPrice: decimal.NewFromInt(50000), Leverage: decimal.NewFromInt(10)},
	}}
	placer := &mockPlacer{}
	engine := NewEngine(decimal.NewFromFloat(0.005), fetcher, placer)

	// 空仓破产价 = 50000 * (1+0.1) = 55000, mark 56000 > 55000 → 触发
	result, _ := engine.CheckAndLiquidate(context.Background(), 1, decimal.NewFromInt(56000))
	if result.Status != "full_liquidation" {
		t.Errorf("expected full_liquidation, got %s", result.Status)
	}
}
