package last

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestLastPrice(t *testing.T) {
	tr := NewTracker(100)

	tr.Record("BTCUSDT", decimal.NewFromInt(50000), decimal.NewFromFloat(1.5))

	price, ok := tr.GetLastPrice("BTCUSDT")
	if !ok {
		t.Fatal("expected price found")
	}
	if price.String() != "50000" {
		t.Errorf("expected 50000, got %s", price.String())
	}
}

func TestLastPriceUpdates(t *testing.T) {
	tr := NewTracker(100)

	tr.Record("BTCUSDT", decimal.NewFromInt(50000), decimal.NewFromFloat(1.0))
	tr.Record("BTCUSDT", decimal.NewFromInt(50100), decimal.NewFromFloat(0.5))

	price, _ := tr.GetLastPrice("BTCUSDT")
	if price.String() != "50100" {
		t.Errorf("expected latest 50100, got %s", price.String())
	}

	// 历史记录
	hist := tr.GetHistory("BTCUSDT", 10)
	if len(hist) != 2 {
		t.Errorf("expected 2 history entries, got %d", len(hist))
	}
}

func TestPriceNotFound(t *testing.T) {
	tr := NewTracker(100)
	_, ok := tr.GetLastPrice("UNKNOWN")
	if ok {
		t.Fatal("expected not found for unknown symbol")
	}
}
