// Package ledger 复式记账账本模块接口定义。
package ledger

import (
	"context"

	"github.com/easonspring/web3-exchange/internal/common/types"
)

// LedgerService 账本服务接口
type LedgerService interface {
	// RecordEntry 记录一笔分录（保证原子性）
	RecordEntry(ctx context.Context, entry *types.JournalEntry) error
	// RecordDoubleEntry 记录复式分录（debit = credit 校验）
	RecordDoubleEntry(ctx context.Context, debit, credit *types.JournalEntry) error
	// GetBalanceHistory 获取余额变更历史
	GetBalanceHistory(ctx context.Context, userID int64, currency string, limit, offset int) ([]*types.JournalEntry, error)
	// GetTrialBalance 试算平衡表
	GetTrialBalance(ctx context.Context) (*TrialBalance, error)
}

// TrialBalance 试算平衡
type TrialBalance struct {
	Currency      string `json:"currency"`
	TotalDebit    string `json:"total_debit"`
	TotalCredit   string `json:"total_credit"`
	IsBalanced    bool   `json:"is_balanced"`
	Difference    string `json:"difference,omitempty"`
}

// SettlementService 结算服务接口
type SettlementService interface {
	// SettleFees 结算手续费
	SettleFees(ctx context.Context, symbol string) error
	// SettleFunding 结算资金费（永续合约）
	SettleFunding(ctx context.Context, symbol string) error
	// DailySettlement 日终结算
	DailySettlement(ctx context.Context) error
}

// JournalRepository 分录仓储接口
type JournalRepository interface {
	Insert(ctx context.Context, entry *types.JournalEntry) error
	InsertBatch(ctx context.Context, entries []*types.JournalEntry) error
	Query(ctx context.Context, filter *JournalFilter) ([]*types.JournalEntry, error)
}

// JournalFilter 分录查询过滤
type JournalFilter struct {
	UserID   int64  `json:"user_id,omitempty"`
	Currency string `json:"currency,omitempty"`
	BizType  string `json:"biz_type,omitempty"`
	BizID    string `json:"biz_id,omitempty"`
	From     int64  `json:"from,omitempty"`
	To       int64  `json:"to,omitempty"`
	Limit    int    `json:"limit"`
	Offset   int    `json:"offset"`
}
