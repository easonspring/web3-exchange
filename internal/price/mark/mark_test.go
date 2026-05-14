package mark

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestMarkPrice(t *testing.T) {
	c := NewCalculator()
	index := decimal.NewFromInt(50000)
	funding := decimal.NewFromFloat(0.001) // 0.1%

	mp := c.Calculate("BTCUSDT", index, funding)

	// mark = 50000 * (1 + 0.001) = 50050
	expected := decimal.NewFromInt(50050)
	if !mp.MarkPrice.Equal(expected) {
		t.Errorf("expected %s, got %s", expected.String(), mp.MarkPrice.String())
	}
}

func TestMarkPriceFundingCap(t *testing.T) {
	c := NewCalculator()
	index := decimal.NewFromInt(100)
	funding := decimal.NewFromFloat(0.1) // 10%, 超过 5% 上限

	mp := c.Calculate("BTCUSDT", index, funding)

	// mark = 100 * (1 + 0.05) = 105
	expected := decimal.NewFromInt(105)
	if !mp.MarkPrice.Equal(expected) {
		t.Errorf("expected %s (capped), got %s", expected.String(), mp.MarkPrice.String())
	}
}

func TestMarkPriceNegativeFunding(t *testing.T) {
	c := NewCalculator()
	index := decimal.NewFromInt(50000)
	funding := decimal.NewFromFloat(-0.002) // -0.2%

	mp := c.Calculate("BTCUSDT", index, funding)

	// mark = 50000 * (1 - 0.002) = 49900
	expected := decimal.NewFromInt(49900)
	if !mp.MarkPrice.Equal(expected) {
		t.Errorf("expected %s, got %s", expected.String(), mp.MarkPrice.String())
	}
}
