package entry

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/ledger/journal"
)

func TestRecordDouble(t *testing.T) {
	repo := journal.NewInMemRepository()
	svc := NewService(repo)
	ctx := context.Background()

	debit := &journal.Entry{
		TxnID: "txn_1", UserID: 1, Currency: "USDT",
		AccountType: 1, EntryType: journal.EntryDebit,
		Amount: decimal.NewFromInt(100), BizType: "trade", BizID: "trade_1",
	}
	credit := &journal.Entry{
		TxnID: "txn_1", UserID: 2, Currency: "USDT",
		AccountType: 1, EntryType: journal.EntryCredit,
		Amount: decimal.NewFromInt(100), BizType: "trade", BizID: "trade_1",
	}

	if err := svc.RecordDouble(ctx, debit, credit); err != nil {
		t.Fatal(err)
	}

	// 试算平衡检查
	tb, _ := svc.GetTrialBalance(ctx, "USDT")
	if !tb.IsBalanced {
		t.Fatal("expected trial balance to be balanced")
	}
}

func TestRecordDoubleMismatch(t *testing.T) {
	repo := journal.NewInMemRepository()
	svc := NewService(repo)
	ctx := context.Background()

	debit := &journal.Entry{
		TxnID: "txn_1", UserID: 1, Currency: "USDT",
		EntryType: journal.EntryDebit, Amount: decimal.NewFromInt(100),
		BizType: "trade", BizID: "trade_1",
	}
	credit := &journal.Entry{
		TxnID: "txn_1", UserID: 2, Currency: "USDT",
		EntryType: journal.EntryCredit, Amount: decimal.NewFromInt(99),
		BizType: "trade", BizID: "trade_1",
	}

	err := svc.RecordDouble(ctx, debit, credit)
	if err == nil {
		t.Fatal("expected mismatch error")
	}
}

func TestTrialBalance(t *testing.T) {
	repo := journal.NewInMemRepository()
	svc := NewService(repo)
	ctx := context.Background()

	// 录入 3 笔分录
	entries := []*journal.DoubleEntry{
		{
			Debit:  &journal.Entry{TxnID: "1", UserID: 1, Currency: "USDT", Amount: decimal.NewFromInt(100), BizType: "trade", BizID: "1", EntryType: journal.EntryDebit, AccountType: 1},
			Credit: &journal.Entry{TxnID: "1", UserID: 2, Currency: "USDT", Amount: decimal.NewFromInt(100), BizType: "trade", BizID: "1", EntryType: journal.EntryCredit, AccountType: 1},
		},
		{
			Debit:  &journal.Entry{TxnID: "2", UserID: 1, Currency: "BTC", Amount: decimal.NewFromInt(1), BizType: "trade", BizID: "2", EntryType: journal.EntryDebit, AccountType: 1},
			Credit: &journal.Entry{TxnID: "2", UserID: 2, Currency: "BTC", Amount: decimal.NewFromInt(1), BizType: "trade", BizID: "2", EntryType: journal.EntryCredit, AccountType: 1},
		},
		{
			Debit:  &journal.Entry{TxnID: "3", UserID: 1, Currency: "USDT", Amount: decimal.NewFromInt(50), BizType: "fee", BizID: "3", EntryType: journal.EntryDebit, AccountType: 1},
			Credit: &journal.Entry{TxnID: "3", UserID: 0, Currency: "USDT", Amount: decimal.NewFromInt(50), BizType: "fee", BizID: "3", EntryType: journal.EntryCredit, AccountType: 1},
		},
	}

	for _, de := range entries {
		if err := svc.RecordDouble(ctx, de.Debit, de.Credit); err != nil {
			t.Fatal(err)
		}
	}

	// USDT 试算平衡
	tb, _ := svc.GetTrialBalance(ctx, "USDT")
	if !tb.IsBalanced {
		t.Errorf("USDT should be balanced: debit=%s credit=%s", tb.TotalDebit.String(), tb.TotalCredit.String())
	}
	if tb.TotalDebit.String() != "150" {
		t.Errorf("expected USDT total debit 150, got %s", tb.TotalDebit.String())
	}

	// 全币种试算平衡
	tbAll, _ := svc.GetTrialBalance(ctx, "")
	if !tbAll.IsBalanced {
		t.Errorf("all currencies should be balanced: debit=%s credit=%s", tbAll.TotalDebit.String(), tbAll.TotalCredit.String())
	}
}

func TestQuery(t *testing.T) {
	repo := journal.NewInMemRepository()
	svc := NewService(repo)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		svc.RecordDouble(ctx,
			&journal.Entry{TxnID: "t", UserID: 1, Currency: "USDT", Amount: decimal.NewFromInt(100), BizType: "trade", BizID: "trade", EntryType: journal.EntryDebit, AccountType: 1},
			&journal.Entry{TxnID: "t", UserID: 2, Currency: "USDT", Amount: decimal.NewFromInt(100), BizType: "trade", BizID: "trade", EntryType: journal.EntryCredit, AccountType: 1},
		)
	}

	// 查询用户1的所有分录
	entries, _ := svc.Query(ctx, &journal.Filter{UserID: 1})
	if len(entries) != 5 {
		t.Errorf("expected 5 entries for user 1, got %d", len(entries))
	}
}
