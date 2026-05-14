// Package asset 资产服务，管理资金流转。
package asset

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/account/balance"
)

// Service 资产服务
type Service struct {
	repo balance.BalanceRepository
}

func NewService(repo balance.BalanceRepository) *Service {
	return &Service{repo: repo}
}

// GetBalance 查询余额
func (s *Service) GetBalance(ctx context.Context, userID int64, currency string, accountType balance.AccountType) (*balance.Balance, error) {
	return s.repo.Get(ctx, userID, currency, accountType)
}

// EnsureBalance 确保余额记录存在（不存在则创建）
func (s *Service) EnsureBalance(ctx context.Context, userID int64, currency string, accountType balance.AccountType) (*balance.Balance, error) {
	b, err := s.repo.Get(ctx, userID, currency, accountType)
	if err == nil {
		return b, nil
	}
	if err != balance.ErrBalanceNotFound {
		return nil, err
	}
	b = &balance.Balance{
		UserID:      userID,
		Currency:    currency,
		AccountType: accountType,
		Available:   decimal.Zero,
		Frozen:      decimal.Zero,
	}
	if err := s.repo.Create(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

// getOrCreateBalance 获取或创建余额记录
func (s *Service) getOrCreateBalance(ctx context.Context, userID int64, currency string, accountType balance.AccountType) (*balance.Balance, error) {
	b, err := s.repo.Get(ctx, userID, currency, accountType)
	if err == nil {
		return b, nil
	}
	if err != balance.ErrBalanceNotFound {
		return nil, err
	}
	b = &balance.Balance{
		UserID: userID, Currency: currency,
		AccountType: accountType, Available: decimal.Zero, Frozen: decimal.Zero,
	}
	if err := s.repo.Create(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

// parseAmount 解析正数金额
func parseAmount(amount string) (decimal.Decimal, error) {
	amt, err := decimal.NewFromString(amount)
	if err != nil {
		return decimal.Zero, fmt.Errorf("invalid amount: %w", err)
	}
	if amt.IsNegative() {
		return decimal.Zero, fmt.Errorf("amount must be positive")
	}
	return amt, nil
}

// Freeze 冻结可用余额
func (s *Service) Freeze(ctx context.Context, userID int64, currency, amount string, accountType balance.AccountType, bizID string) error {
	amt, err := parseAmount(amount)
	if err != nil {
		return err
	}
	b, err := s.repo.Lock(ctx, userID, currency, accountType)
	if err != nil {
		return err
	}
	if err := b.Freeze(amt); err != nil {
		return err
	}
	return s.repo.Save(ctx, b)
}

// Unfreeze 解冻到可用
func (s *Service) Unfreeze(ctx context.Context, userID int64, currency, amount string, accountType balance.AccountType, bizID string) error {
	amt, err := parseAmount(amount)
	if err != nil {
		return err
	}
	b, err := s.repo.Lock(ctx, userID, currency, accountType)
	if err != nil {
		return err
	}
	if err := b.Unfreeze(amt); err != nil {
		return err
	}
	return s.repo.Save(ctx, b)
}

// Deduce 从可用余额扣除（成交扣款）
func (s *Service) Deduce(ctx context.Context, userID int64, currency, amount string, accountType balance.AccountType, bizID string) error {
	amt, err := parseAmount(amount)
	if err != nil {
		return err
	}
	b, err := s.repo.Lock(ctx, userID, currency, accountType)
	if err != nil {
		return err
	}
	if err := b.Deduce(amt); err != nil {
		return err
	}
	return s.repo.Save(ctx, b)
}

// AddAvailable 增加可用余额（充值、成交入账），自动创建余额记录
func (s *Service) AddAvailable(ctx context.Context, userID int64, currency, amount string, accountType balance.AccountType, bizID string) error {
	amt, err := parseAmount(amount)
	if err != nil {
		return err
	}
	b, err := s.getOrCreateBalance(ctx, userID, currency, accountType)
	if err != nil {
		return err
	}
	b.Add(amt)
	return s.repo.Save(ctx, b)
}

// Transfer 划转（同一用户不同账户间）
func (s *Service) Transfer(ctx context.Context, fromUserID, toUserID int64, currency, amount string, fromType, toType balance.AccountType, bizID string) error {
	amt, err := parseAmount(amount)
	if err != nil {
		return err
	}
	from, err := s.repo.Lock(ctx, fromUserID, currency, fromType)
	if err != nil {
		return err
	}
	if err := from.Deduce(amt); err != nil {
		return err
	}
	to, err := s.getOrCreateBalance(ctx, toUserID, currency, toType)
	if err != nil {
		return err
	}
	to.Add(amt)
	if err := s.repo.Save(ctx, from); err != nil {
		return err
	}
	return s.repo.Save(ctx, to)
}
