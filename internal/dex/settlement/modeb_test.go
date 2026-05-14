package settlement

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestBatchCollect(t *testing.T) {
	submitCount := 0
	bc := NewBatchCollector(10, time.Hour, func(ctx context.Context, batch *BatchSettlement) (string, error) {
		submitCount++
		return "0xabc123", nil
	})

	for i := 0; i < 5; i++ {
		bc.AddTrade(context.Background(), &TradeProof{
			TradeID:    "trade_1",
			TakerOrder: "order_1",
			MakerOrder: "order_2",
			Symbol:     "BTCUSDT",
			Price:      decimal.NewFromInt(50000),
			Quantity:   decimal.NewFromInt(1),
		})
	}

	batches := bc.GetBatches(10)
	if len(batches) != 0 {
		t.Fatal("expected no batches yet (batch not full)")
	}

	bc.Flush(context.Background())
	batches = bc.GetBatches(10)
	if len(batches) != 1 {
		t.Fatalf("expected 1 batch, got %d", len(batches))
	}
	if batches[0].Status != "submitted" {
		t.Errorf("expected submitted status, got %s", batches[0].Status)
	}
	if len(batches[0].Trades) != 5 {
		t.Errorf("expected 5 trades in batch, got %d", len(batches[0].Trades))
	}
}

func TestBatchFullAutoSubmit(t *testing.T) {
	submitCount := 0
	bc := NewBatchCollector(3, time.Hour, func(ctx context.Context, batch *BatchSettlement) (string, error) {
		submitCount++
		return "0xabc", nil
	})

	for i := 0; i < 3; i++ {
		bc.AddTrade(context.Background(), &TradeProof{
			TradeID:    "trade_x",
			TakerOrder: "order_a",
			MakerOrder: "order_b",
			Symbol:     "BTCUSDT",
			Price:      decimal.NewFromInt(50000),
			Quantity:   decimal.NewFromInt(1),
		})
	}

	if submitCount != 1 {
		t.Errorf("expected 1 auto-submit, got %d", submitCount)
	}
	// 第 4 笔触发新的批次
	bc.AddTrade(context.Background(), &TradeProof{
		TradeID: "trade_y", TakerOrder: "order_a",
		MakerOrder: "order_b", Symbol: "BTCUSDT",
		Price: decimal.NewFromInt(50000), Quantity: decimal.NewFromInt(1),
	})
	if submitCount != 1 {
		t.Errorf("expected still 1 submit (batch size 3, 4th fills but no batch full), got %d", submitCount)
	}
}
