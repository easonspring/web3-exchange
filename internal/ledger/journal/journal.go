// Package journal 会计分录模块。
//
// 复式记账核心原则：
//   有借必有贷，借贷必相等
//   每一笔分录不可篡改，追加写入
//   每条记录包含余额快照，用于对账兜底
package journal

import (
	"context"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// EntryType 分录类型
type EntryType int8

const (
	EntryDebit  EntryType = 1 // 借方
	EntryCredit EntryType = 2 // 贷方
)

// Entry 会计分录
type Entry struct {
	ID          int64           `json:"id"`
	TxnID       string          `json:"txn_id"`        // 全局唯一事务ID
	UserID      int64           `json:"user_id"`       // 用户ID
	Currency    string          `json:"currency"`      // 币种
	AccountType int8            `json:"account_type"`  // 账户类型 1=现货 2=合约 3=资金
	EntryType   EntryType       `json:"entry_type"`    // 借/贷
	Amount      decimal.Decimal `json:"amount"`        // 金额
	BalanceBefore decimal.Decimal `json:"balance_before"` // 操作前余额
	BalanceAfter  decimal.Decimal `json:"balance_after"`  // 操作后余额
	BizType     string          `json:"biz_type"`      // 业务类型：trade/deposit/withdraw/fee/funding
	BizID       string          `json:"biz_id"`        // 业务ID
	Remark      string          `json:"remark,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

// DoubleEntry 复式分录对（借贷配对）
type DoubleEntry struct {
	Debit  *Entry
	Credit *Entry
}

// Validate 校验借贷平衡
func (de *DoubleEntry) Validate() error {
	if de.Debit == nil || de.Credit == nil {
		return ErrIncompleteEntry
	}
	if !de.Debit.Amount.Equal(de.Credit.Amount) {
		return ErrDebitCreditMismatch
	}
	if de.Debit.TxnID != de.Credit.TxnID {
		return ErrTxnIDMismatch
	}
	if de.Debit.BizType != de.Credit.BizType {
		return ErrBizTypeMismatch
	}
	return nil
}

// Repository 分录仓储接口
type Repository interface {
	// Insert 写入一条分录
	Insert(ctx context.Context, entry *Entry) error
	// InsertDouble 写入一对借贷分录（原子操作）
	InsertDouble(ctx context.Context, debit, credit *Entry) error
	// Query 查询分录
	Query(ctx context.Context, filter *Filter) ([]*Entry, error)
	// GetTrialBalance 试算平衡
	GetTrialBalance(ctx context.Context, currency string) (*TrialBalance, error)
}

// Filter 查询过滤器
type Filter struct {
	UserID   int64  `json:"user_id,omitempty"`
	Currency string `json:"currency,omitempty"`
	BizType  string `json:"biz_type,omitempty"`
	BizID    string `json:"biz_id,omitempty"`
	From     int64  `json:"from,omitempty"`
	To       int64  `json:"to,omitempty"`
	Limit    int    `json:"limit"`
	Offset   int    `json:"offset"`
}

// TrialBalance 试算平衡表
type TrialBalance struct {
	Currency    string          `json:"currency"`
	TotalDebit  decimal.Decimal `json:"total_debit"`
	TotalCredit decimal.Decimal `json:"total_credit"`
	IsBalanced  bool            `json:"is_balanced"`
	Diff        decimal.Decimal `json:"diff,omitempty"`
}

// InMemRepository 内存版分录仓储
type InMemRepository struct {
	mu      sync.RWMutex
	entries []*Entry
	seq     int64
}

func NewInMemRepository() *InMemRepository {
	return &InMemRepository{
		entries: make([]*Entry, 0),
		seq:     0,
	}
}

func (r *InMemRepository) Insert(ctx context.Context, entry *Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seq++
	entry.ID = r.seq
	entry.CreatedAt = time.Now()
	r.entries = append(r.entries, entry)
	return nil
}

func (r *InMemRepository) InsertDouble(ctx context.Context, debit, credit *Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seq++
	debit.ID = r.seq
	debit.CreatedAt = time.Now()
	r.seq++
	credit.ID = r.seq
	credit.CreatedAt = time.Now()
	r.entries = append(r.entries, debit, credit)
	return nil
}

func (r *InMemRepository) Query(ctx context.Context, filter *Filter) ([]*Entry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*Entry
	for _, e := range r.entries {
		if filter.UserID > 0 && e.UserID != filter.UserID {
			continue
		}
		if filter.Currency != "" && e.Currency != filter.Currency {
			continue
		}
		if filter.BizType != "" && e.BizType != filter.BizType {
			continue
		}
		if filter.BizID != "" && e.BizID != filter.BizID {
			continue
		}
		result = append(result, e)
	}

	// 分页
	if filter.Limit > 0 && filter.Offset < len(result) {
		end := filter.Offset + filter.Limit
		if end > len(result) {
			end = len(result)
		}
		result = result[filter.Offset:end]
	}

	return result, nil
}

func (r *InMemRepository) GetTrialBalance(ctx context.Context, currency string) (*TrialBalance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tb := &TrialBalance{Currency: currency}
	for _, e := range r.entries {
		if currency != "" && e.Currency != currency {
			continue
		}
		switch e.EntryType {
		case EntryDebit:
			tb.TotalDebit = tb.TotalDebit.Add(e.Amount)
		case EntryCredit:
			tb.TotalCredit = tb.TotalCredit.Add(e.Amount)
		}
	}
	tb.IsBalanced = tb.TotalDebit.Equal(tb.TotalCredit)
	if !tb.IsBalanced {
		tb.Diff = tb.TotalDebit.Sub(tb.TotalCredit)
	}
	return tb, nil
}
