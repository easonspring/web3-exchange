// Package account 资金系统模块接口定义。
package account

import (
	"context"

	"github.com/easonspring/web3-exchange/internal/common/types"
)

// AssetService 资产服务接口
type AssetService interface {
	// GetBalance 查询用户币种余额
	GetBalance(ctx context.Context, userID int64, currency string) (*types.Balance, error)
	// GetBalances 查询用户所有币种余额
	GetBalances(ctx context.Context, userID int64) ([]*types.Balance, error)
	// Freeze 冻结资金
	Freeze(ctx context.Context, userID int64, currency, amount string, bizID string) error
	// Unfreeze 解冻资金
	Unfreeze(ctx context.Context, userID int64, currency, amount string, bizID string) error
	// Transfer 转账（内部划转）
	Transfer(ctx context.Context, fromUserID, toUserID int64, currency, amount string, bizType string) error
}

// AccountRepository 账户仓储接口
type AccountRepository interface {
	// GetBalance 查询余额
	GetBalance(ctx context.Context, userID int64, currency string) (*types.Balance, error)
	// UpdateBalance 更新余额（乐观锁）
	UpdateBalance(ctx context.Context, old, new *types.Balance) error
	// CreateBalance 创建余额记录
	CreateBalance(ctx context.Context, b *types.Balance) error
	// LockBalance 锁行（悲观锁）
	LockBalance(ctx context.Context, userID int64, currency string) (*types.Balance, error)
}
