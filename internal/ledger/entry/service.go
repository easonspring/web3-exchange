// Package entry 账本服务，管理复式记账流程。
package entry

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/ledger/journal"
)

// Service 账本服务
type Service struct {
	repo journal.Repository
}

func NewService(repo journal.Repository) *Service {
	return &Service{repo: repo}
}

// RecordDouble 记录一笔复式记账
func (s *Service) RecordDouble(ctx context.Context, debit, credit *journal.Entry) error {
	de := &journal.DoubleEntry{Debit: debit, Credit: credit}
	if err := de.Validate(); err != nil {
		return fmt.Errorf("double entry validation failed: %w", err)
	}
	return s.repo.InsertDouble(ctx, debit, credit)
}

// RecordTrade 记录成交的双向会计分录（买方和卖方）
func (s *Service) RecordTrade(ctx context.Context, txnID string, buyerID, sellerID int64, currency string, amount, feeBuyer, feeSeller decimal.Decimal, tradeID string) error {
	// 买方：扣钱
	buyerDebit := &journal.Entry{
		TxnID: txnID, UserID: buyerID, Currency: currency,
		AccountType: 1, EntryType: journal.EntryDebit,
		Amount: amount, BizType: "trade", BizID: tradeID,
		Remark: "buyer pays",
	}
	// 卖方：收钱
	sellerCredit := &journal.Entry{
		TxnID: txnID, UserID: sellerID, Currency: currency,
		AccountType: 1, EntryType: journal.EntryCredit,
		Amount: amount, BizType: "trade", BizID: tradeID,
		Remark: "seller receives",
	}
	if err := s.RecordDouble(ctx, buyerDebit, sellerCredit); err != nil {
		return err
	}

	// 手续费：买方扣手续费
	if !feeBuyer.IsZero() {
		feeEntry := &journal.Entry{
			TxnID: txnID + "_fee", UserID: buyerID, Currency: currency,
			AccountType: 1, EntryType: journal.EntryDebit,
			Amount: feeBuyer, BizType: "fee", BizID: tradeID,
			Remark: "buyer fee",
		}
		feeIncome := &journal.Entry{
			TxnID: txnID + "_fee", UserID: 0, Currency: currency,
			AccountType: 1, EntryType: journal.EntryCredit,
			Amount: feeBuyer, BizType: "fee", BizID: tradeID,
			Remark: "exchange fee income",
		}
		if err := s.RecordDouble(ctx, feeEntry, feeIncome); err != nil {
			return err
		}
	}

	return nil
}

// RecordDeposit 记录充值入账
func (s *Service) RecordDeposit(ctx context.Context, txnID string, userID int64, currency, amount string, depositID string) error {
	amt, err := decimal.NewFromString(amount)
	if err != nil {
		return fmt.Errorf("invalid amount: %w", err)
	}

	// 资金账户增加
	credit := &journal.Entry{
		TxnID: txnID, UserID: userID, Currency: currency,
		AccountType: 3, EntryType: journal.EntryCredit,
		Amount: amt, BizType: "deposit", BizID: depositID,
		Remark: "deposit credit",
	}
	// 总账增加（虚拟账户 0 表示平台）
	debit := &journal.Entry{
		TxnID: txnID, UserID: 0, Currency: currency,
		AccountType: 3, EntryType: journal.EntryDebit,
		Amount: amt, BizType: "deposit", BizID: depositID,
		Remark: "deposit debit (platform)",
	}
	return s.RecordDouble(ctx, debit, credit)
}

// RecordWithdraw 记录提现
func (s *Service) RecordWithdraw(ctx context.Context, txnID string, userID int64, currency, amount, fee string, withdrawID string) error {
	amt, err := decimal.NewFromString(amount)
	if err != nil {
		return fmt.Errorf("invalid amount: %w", err)
	}
	feeAmt, err := decimal.NewFromString(fee)
	if err != nil {
		return fmt.Errorf("invalid fee: %w", err)
	}

	total := amt.Add(feeAmt)

	// 用户资金账户减少
	credit := &journal.Entry{
		TxnID: txnID, UserID: userID, Currency: currency,
		AccountType: 3, EntryType: journal.EntryCredit,
		Amount: total, BizType: "withdraw", BizID: withdrawID,
		Remark: "withdraw deduction",
	}
	debit := &journal.Entry{
		TxnID: txnID, UserID: 0, Currency: currency,
		AccountType: 3, EntryType: journal.EntryDebit,
		Amount: total, BizType: "withdraw", BizID: withdrawID,
		Remark: "withdraw (platform)",
	}
	return s.RecordDouble(ctx, debit, credit)
}

// GetTrialBalance 获取试算平衡
func (s *Service) GetTrialBalance(ctx context.Context, currency string) (*journal.TrialBalance, error) {
	return s.repo.GetTrialBalance(ctx, currency)
}

// Query 查询分录
func (s *Service) Query(ctx context.Context, filter *journal.Filter) ([]*journal.Entry, error) {
	return s.repo.Query(ctx, filter)
}
