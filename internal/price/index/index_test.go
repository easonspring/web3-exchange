package index

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
)

func mustD(s string) decimal.Decimal {
	d, _ := decimal.NewFromString(s)
	return d
}

func TestAggregatorSingleProvider(t *testing.T) {
	a := NewAggregator(0)
	a.AddProvider(Provider{
		Name:   "binance",
		Weight: decimal.NewFromInt(1),
		Fetch: func(ctx context.Context, symbol string) (decimal.Decimal, error) {
			return mustD("50000"), nil
		},
	})

	price, err := a.GetIndexPrice(context.Background(), "BTCUSDT")
	if err != nil {
		t.Fatal(err)
	}
	if price.String() != "50000" {
		t.Errorf("expected 50000, got %s", price.String())
	}
}

func TestAggregatorWeightedAverage(t *testing.T) {
	a := NewAggregator(0)
	a.AddProvider(Provider{
		Name: "binance", Weight: decimal.NewFromInt(40),
		Fetch: func(ctx context.Context, symbol string) (decimal.Decimal, error) {
			return mustD("50000"), nil
		},
	})
	a.AddProvider(Provider{
		Name: "coinbase", Weight: decimal.NewFromInt(30),
		Fetch: func(ctx context.Context, symbol string) (decimal.Decimal, error) {
			return mustD("50100"), nil
		},
	})
	a.AddProvider(Provider{
		Name: "chainlink", Weight: decimal.NewFromInt(30),
		Fetch: func(ctx context.Context, symbol string) (decimal.Decimal, error) {
			return mustD("49900"), nil
		},
	})

	price, err := a.GetIndexPrice(context.Background(), "BTCUSDT")
	if err != nil {
		t.Fatal(err)
	}
	// 去掉最高 50100 和最低 49900，只剩 50000
	if price.String() != "50000" {
		t.Errorf("expected 50000 after outlier removal, got %s", price.String())
	}
}
