// Package balance 余额领域模型与仓储实现。
package balance

import (
	"context"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// AccountType 账户类型
type AccountType int8

const (
	AccountTypeSpot    AccountType = 1 // 现货账户
	AccountTypeContract AccountType = 2 // 合约账户
	AccountTypeFund    AccountType = 3 // 资金账户
)

// Balance 余额模型
type Balance struct {
	UserID      int64
	Currency    string
	AccountType AccountType
	Available   decimal.Decimal
	Frozen      decimal.Decimal
	Version     int64 // 乐观锁
	UpdatedAt   time.Time
}

func (b *Balance) Total() decimal.Decimal {
	return b.Available.Add(b.Frozen)
}

// Freeze 冻结可用余额
func (b *Balance) Freeze(amount decimal.Decimal) error {
	if b.Available.LessThan(amount) {
		return ErrInsufficientBalance
	}
	b.Available = b.Available.Sub(amount)
	b.Frozen = b.Frozen.Add(amount)
	return nil
}

// Unfreeze 解冻到可用
func (b *Balance) Unfreeze(amount decimal.Decimal) error {
	if b.Frozen.LessThan(amount) {
		return ErrInsufficientFrozen
	}
	b.Frozen = b.Frozen.Sub(amount)
	b.Available = b.Available.Add(amount)
	return nil
}

// Deduce 从可用余额扣除（成交后扣除）
func (b *Balance) Deduce(amount decimal.Decimal) error {
	if b.Available.LessThan(amount) {
		return ErrInsufficientBalance
	}
	b.Available = b.Available.Sub(amount)
	return nil
}

// Add 增加可用余额（充值、成交入账）
func (b *Balance) Add(amount decimal.Decimal) {
	b.Available = b.Available.Add(amount)
}

// BalanceRepository 余额仓储接口
type BalanceRepository interface {
	// Get 获取余额
	Get(ctx context.Context, userID int64, currency string, accountType AccountType) (*Balance, error)
	// Save 保存余额（乐观锁）
	Save(ctx context.Context, b *Balance) error
	// Create 创建余额记录
	Create(ctx context.Context, b *Balance) error
	// Lock 锁行查询（悲观锁，事务内使用）
	Lock(ctx context.Context, userID int64, currency string, accountType AccountType) (*Balance, error)
}

// InMemBalanceRepository 内存版余额仓储
type InMemBalanceRepository struct {
	mu sync.RWMutex
	// key: userID:currency:accountType
	data map[string]*Balance
}

func NewInMemBalanceRepository() *InMemBalanceRepository {
	return &InMemBalanceRepository{data: make(map[string]*Balance)}
}

func key(userID int64, currency string, accountType AccountType) string {
	return string(rune(userID)) + ":" + currency + ":" + string(rune(accountType))
}

func (r *InMemBalanceRepository) Get(ctx context.Context, userID int64, currency string, accountType AccountType) (*Balance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.data[key(userID, currency, accountType)]
	if !ok {
		return nil, ErrBalanceNotFound
	}
	return b, nil
}

func (r *InMemBalanceRepository) Save(ctx context.Context, b *Balance) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := key(b.UserID, b.Currency, b.AccountType)
	existing, ok := r.data[k]
	if !ok {
		return ErrBalanceNotFound
	}
	if existing.Version != b.Version {
		return ErrVersionConflict
	}
	b.Version++
	b.UpdatedAt = time.Now()
	r.data[k] = b
	return nil
}

func (r *InMemBalanceRepository) Create(ctx context.Context, b *Balance) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := key(b.UserID, b.Currency, b.AccountType)
	if _, ok := r.data[k]; ok {
		return ErrBalanceExists
	}
	b.Version = 1
	b.UpdatedAt = time.Now()
	r.data[k] = b
	return nil
}

func (r *InMemBalanceRepository) Lock(ctx context.Context, userID int64, currency string, accountType AccountType) (*Balance, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.data[key(userID, currency, accountType)]
	if !ok {
		return nil, ErrBalanceNotFound
	}
	return b, nil
}
