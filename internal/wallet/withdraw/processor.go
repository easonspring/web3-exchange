// Package withdraw 提现处理服务。
//
// 流程：申请 → 风控 → 签名 → 广播 → 确认
package withdraw

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/wallet/chain"
)

// Status 提现状态
type Status int8

const (
	StatusPending  Status = 0 // 待处理
	StatusSigning  Status = 1 // 签名中
	StatusBroadcast Status = 2 // 已广播
	StatusConfirmed Status = 3 // 链上确认
	StatusFailed   Status = 4 // 失败
	StatusRejected Status = 5 // 风控拒绝
)

// Request 提现请求
type Request struct {
	UserID      int64           `json:"user_id"`
	ChainID     string          `json:"chain_id"`
	Address     string          `json:"address"`
	Currency    string          `json:"currency"`
	Amount      decimal.Decimal `json:"amount"`
	Fee         decimal.Decimal `json:"fee"`
}

// Record 提现记录
type Record struct {
	ID        int64           `json:"id"`
	UserID    int64           `json:"user_id"`
	ChainID   string          `json:"chain_id"`
	Address   string          `json:"address"`
	Currency  string          `json:"currency"`
	Amount    decimal.Decimal `json:"amount"`
	Fee       decimal.Decimal `json:"fee"`
	TxHash    string          `json:"tx_hash,omitempty"`
	SignedTx  string          `json:"-"`
	Status    Status          `json:"status"`
	RiskCheck bool            `json:"risk_check"` // true=pass
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// Signer 签名接口
type Signer interface {
	SignWithdraw(ctx context.Context, req *Request, hotWalletKey interface{}) (signedTx string, txHash string, err error)
}

// RiskChecker 风控检查接口
type RiskChecker interface {
	CheckWithdraw(ctx context.Context, userID int64, currency, amount string) (bool, error)
}

// Processor 提现处理器
type Processor struct {
	chainID  string
	adapter  chain.Adapter
	signer   Signer
	risk     RiskChecker

	records []*Record
	mu      sync.RWMutex
	seq     atomic.Int64

	maxRetries int
}

func NewProcessor(chainID string, adapter chain.Adapter, signer Signer, risk RiskChecker) *Processor {
	return &Processor{
		chainID:    chainID,
		adapter:    adapter,
		signer:     signer,
		risk:       risk,
		records:    make([]*Record, 0),
		maxRetries: 3,
	}
}

// Submit 提交提现申请
func (p *Processor) Submit(ctx context.Context, req *Request) (*Record, error) {
	// 风控检查
	if p.risk != nil {
		pass, err := p.risk.CheckWithdraw(ctx, req.UserID, req.Currency, req.Amount.String())
		if err != nil {
			return nil, fmt.Errorf("risk check error: %w", err)
		}
		if !pass {
			rec := p.addRecord(req, StatusRejected, false)
			return rec, fmt.Errorf("withdraw rejected by risk control")
		}
	}

	rec := p.addRecord(req, StatusPending, true)
	go p.process(ctx, rec)
	return rec, nil
}

// addRecord 创建提现记录
func (p *Processor) addRecord(req *Request, status Status, riskPass bool) *Record {
	p.mu.Lock()
	defer p.mu.Unlock()
	rec := &Record{
		ID:        p.seq.Add(1),
		UserID:    req.UserID,
		ChainID:   req.ChainID,
		Address:   req.Address,
		Currency:  req.Currency,
		Amount:    req.Amount,
		Fee:       req.Fee,
		Status:    status,
		RiskCheck: riskPass,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	p.records = append(p.records, rec)
	return rec
}

// process 处理提现（异步）
func (p *Processor) process(ctx context.Context, rec *Record) {
	// 签名
	rec.Status = StatusSigning
	rec.UpdatedAt = time.Now()

	signedTx, txHash, err := p.signer.SignWithdraw(ctx, &Request{
		UserID: rec.UserID, ChainID: rec.ChainID,
		Address: rec.Address, Currency: rec.Currency,
		Amount: rec.Amount, Fee: rec.Fee,
	}, nil)
	if err != nil {
		rec.Status = StatusFailed
		rec.UpdatedAt = time.Now()
		return
	}

	rec.SignedTx = signedTx
	rec.TxHash = txHash

	// 广播交易（带重试）
	for i := 0; i < p.maxRetries; i++ {
		txHash, err = p.adapter.SendTx(ctx, signedTx)
		if err == nil {
			rec.TxHash = txHash
			rec.Status = StatusBroadcast
			rec.UpdatedAt = time.Now()
			go p.waitConfirmation(ctx, rec)
			return
		}
		time.Sleep(time.Second * time.Duration(i+1))
	}

	rec.Status = StatusFailed
	rec.UpdatedAt = time.Now()
}

// waitConfirmation 等待链上确认
func (p *Processor) waitConfirmation(ctx context.Context, rec *Record) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	timeout := time.After(30 * time.Minute)
	for {
		select {
		case <-ctx.Done():
			return
		case <-timeout:
			return
		case <-ticker.C:
			status, err := p.adapter.GetTxStatus(ctx, rec.TxHash)
			if err != nil {
				continue
			}
			if status.Success {
				p.mu.Lock()
				rec.Status = StatusConfirmed
				rec.UpdatedAt = time.Now()
				p.mu.Unlock()
				return
			}
		}
	}
}

// GetRecords 获取提现记录
func (p *Processor) GetRecords(userID int64, limit int) []*Record {
	p.mu.RLock()
	defer p.mu.RUnlock()
	var result []*Record
	for i := len(p.records) - 1; i >= 0 && len(result) < limit; i-- {
		if userID <= 0 || p.records[i].UserID == userID {
			result = append(result, p.records[i])
		}
	}
	return result
}
