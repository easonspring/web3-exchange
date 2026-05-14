package asset

import (
	"context"
	"testing"

	"github.com/easonspring/web3-exchange/internal/account/balance"
)

func TestEnsureBalance(t *testing.T) {
	repo := balance.NewInMemBalanceRepository()
	svc := NewService(repo)
	ctx := context.Background()

	b, err := svc.EnsureBalance(ctx, 1, "USDT", balance.AccountTypeSpot)
	if err != nil {
		t.Fatal(err)
	}
	if b.Available.String() != "0" {
		t.Errorf("expected 0 available, got %s", b.Available.String())
	}

	// 再次获取应返回同一个
	b2, err := svc.EnsureBalance(ctx, 1, "USDT", balance.AccountTypeSpot)
	if err != nil {
		t.Fatal(err)
	}
	if b2.Available.String() != "0" {
		t.Errorf("expected 0 available on second get, got %s", b2.Available.String())
	}
}

func TestFreezeAndUnfreeze(t *testing.T) {
	repo := balance.NewInMemBalanceRepository()
	svc := NewService(repo)
	ctx := context.Background()

	// 先加钱
	svc.AddAvailable(ctx, 1, "USDT", "1000", balance.AccountTypeSpot, "deposit_1")

	// 冻结 100
	if err := svc.Freeze(ctx, 1, "USDT", "100", balance.AccountTypeSpot, "order_1"); err != nil {
		t.Fatal(err)
	}

	b, _ := svc.GetBalance(ctx, 1, "USDT", balance.AccountTypeSpot)
	if b.Available.String() != "900" {
		t.Errorf("expected 900 available, got %s", b.Available.String())
	}
	if b.Frozen.String() != "100" {
		t.Errorf("expected 100 frozen, got %s", b.Frozen.String())
	}

	// 解冻 50
	if err := svc.Unfreeze(ctx, 1, "USDT", "50", balance.AccountTypeSpot, "cancel_1"); err != nil {
		t.Fatal(err)
	}

	b, _ = svc.GetBalance(ctx, 1, "USDT", balance.AccountTypeSpot)
	if b.Available.String() != "950" {
		t.Errorf("expected 950 available, got %s", b.Available.String())
	}
	if b.Frozen.String() != "50" {
		t.Errorf("expected 50 frozen, got %s", b.Frozen.String())
	}
}

func TestDeduce(t *testing.T) {
	repo := balance.NewInMemBalanceRepository()
	svc := NewService(repo)
	ctx := context.Background()

	svc.AddAvailable(ctx, 1, "USDT", "500", balance.AccountTypeSpot, "deposit_1")

	if err := svc.Deduce(ctx, 1, "USDT", "200", balance.AccountTypeSpot, "trade_1"); err != nil {
		t.Fatal(err)
	}

	b, _ := svc.GetBalance(ctx, 1, "USDT", balance.AccountTypeSpot)
	if b.Available.String() != "300" {
		t.Errorf("expected 300 available, got %s", b.Available.String())
	}
}

func TestInsufficientBalance(t *testing.T) {
	repo := balance.NewInMemBalanceRepository()
	svc := NewService(repo)
	ctx := context.Background()

	svc.AddAvailable(ctx, 1, "USDT", "100", balance.AccountTypeSpot, "deposit_1")

	err := svc.Freeze(ctx, 1, "USDT", "200", balance.AccountTypeSpot, "order_1")
	if err == nil {
		t.Fatal("expected insufficient balance error")
	}
}

func TestTransfer(t *testing.T) {
	repo := balance.NewInMemBalanceRepository()
	svc := NewService(repo)
	ctx := context.Background()

	svc.AddAvailable(ctx, 1, "USDT", "1000", balance.AccountTypeSpot, "deposit_1")

	if err := svc.Transfer(ctx, 1, 1, "USDT", "300", balance.AccountTypeSpot, balance.AccountTypeContract, "transfer_1"); err != nil {
		t.Fatal(err)
	}

	spot, _ := svc.GetBalance(ctx, 1, "USDT", balance.AccountTypeSpot)
	contract, _ := svc.GetBalance(ctx, 1, "USDT", balance.AccountTypeContract)

	if spot.Available.String() != "700" {
		t.Errorf("expected 700 in spot, got %s", spot.Available.String())
	}
	if contract.Available.String() != "300" {
		t.Errorf("expected 300 in contract, got %s", contract.Available.String())
	}
}

func TestOptimisticLock(t *testing.T) {
	repo := balance.NewInMemBalanceRepository()
	svc := NewService(repo)
	ctx := context.Background()

	svc.AddAvailable(ctx, 1, "USDT", "1000", balance.AccountTypeSpot, "deposit_1")

	// 并发扣款模拟
	done := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			done <- svc.Deduce(ctx, 1, "USDT", "600", balance.AccountTypeSpot, "trade_concurrent")
		}()
	}

	err1, err2 := <-done, <-done
	if err1 != nil && err2 != nil {
		t.Fatal("expected at least one succeed, both failed")
	}
	// 一个成功一个因余额不足或版本冲突失败
	b, _ := svc.GetBalance(ctx, 1, "USDT", balance.AccountTypeSpot)
	if b.Available.String() != "400" && b.Available.String() != "1000" {
		t.Errorf("expected 400 or 1000, got %s", b.Available.String())
	}
}
