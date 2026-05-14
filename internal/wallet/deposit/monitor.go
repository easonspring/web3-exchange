// Package deposit 充值监控服务。
//
// 流程：区块扫描 → 交易解析 → 确认检查 → 入账
package deposit

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/easonspring/web3-exchange/internal/wallet/chain"
	"github.com/shopspring/decimal"
)

// Record 充值记录
type Record struct {
	ID              int64           `json:"id"`
	UserID          int64           `json:"user_id"`
	ChainID         string          `json:"chain_id"`
	TxHash          string          `json:"tx_hash"`
	FromAddress     string          `json:"from_address"`
	ToAddress       string          `json:"to_address"`
	Currency        string          `json:"currency"`
	Amount          decimal.Decimal `json:"amount"`
	Confirmations   uint64          `json:"confirmations"`
	RequiredConfs   uint64          `json:"required_confirmations"`
	Status          Status          `json:"status"` // pending / confirmed / collected
	CollectedTxHash string          `json:"collected_tx_hash,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	ConfirmedAt     *time.Time      `json:"confirmed_at,omitempty"`
}

// Status 充值状态
type Status int8

const (
	StatusPending   Status = 0
	StatusConfirmed Status = 1
	StatusCollected Status = 2
)

// AddressProvider 地址查询接口
type AddressProvider interface {
	GetDepositAddresses(ctx context.Context, chainID string) (map[string]int64, error) // address → userID
}

// CreditHandler 入账回调
type CreditHandler func(ctx context.Context, record *Record) error

// CollectorHandler 归集回调
type CollectorHandler func(ctx context.Context, record *Record) (string, error)

// Monitor 充值监控器
type Monitor struct {
	chainID  string
	adapter  chain.Adapter
	provider AddressProvider
	onCredit CreditHandler
	onCollect CollectorHandler

	records      []*Record
	mu           sync.RWMutex
	seq          atomic.Int64
	scanInterval time.Duration
	requiredConfs uint64
}

func NewMonitor(
	chainID string, adapter chain.Adapter, provider AddressProvider,
	onCredit CreditHandler, onCollect CollectorHandler,
	scanInterval time.Duration, requiredConfs uint64,
) *Monitor {
	return &Monitor{
		chainID:       chainID,
		adapter:       adapter,
		provider:      provider,
		onCredit:      onCredit,
		onCollect:     onCollect,
		records:       make([]*Record, 0),
		scanInterval:  scanInterval,
		requiredConfs: requiredConfs,
	}
}

// Start 启动扫描循环
func (m *Monitor) Start(ctx context.Context) error {
	ticker := time.NewTicker(m.scanInterval)
	defer ticker.Stop()

	// 初始化：从当前块开始
	currentBlock, err := m.adapter.GetBlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("get block number: %w", err)
	}
	lastScanned := currentBlock

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			lastScanned = m.scanBlocks(ctx, lastScanned)
		}
	}
}

// scanBlocks 扫描新区块
func (m *Monitor) scanBlocks(ctx context.Context, fromBlock uint64) uint64 {
	currentBlock, err := m.adapter.GetBlockNumber(ctx)
	if err != nil {
		return fromBlock
	}
	if currentBlock <= fromBlock {
		return fromBlock
	}

	// 获取所有充值地址
	addresses, err := m.provider.GetDepositAddresses(ctx, m.chainID)
	if err != nil {
		return fromBlock
	}

	addressSet := make(map[string]int64, len(addresses))
	for addr, uid := range addresses {
		addressSet[addr] = uid
	}

	for bn := fromBlock + 1; bn <= currentBlock; bn++ {
		logs, err := m.adapter.GetLogs(ctx, bn, bn, "")
		if err != nil {
			continue
		}
		for _, log := range logs {
			userID, ok := addressSet[log.To]
			if !ok {
				continue
			}
			m.processDeposit(ctx, userID, log)
		}

		// 确认检查
		m.checkConfirmations(ctx, bn, currentBlock)
	}

	return currentBlock
}

// processDeposit 处理一笔充值
func (m *Monitor) processDeposit(ctx context.Context, userID int64, log *chain.TransferLog) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 去重
	for _, r := range m.records {
		if r.TxHash == log.TxHash && r.ToAddress == log.To {
			return
		}
	}

	amount := chain.ToDecimals(log.Value, 18)
	now := time.Now()

	record := &Record{
		ID:              m.seq.Add(1),
		UserID:          userID,
		ChainID:         m.chainID,
		TxHash:          log.TxHash,
		FromAddress:     log.From,
		ToAddress:       log.To,
		Currency:        log.Currency,
		Amount:          amount,
		Confirmations:   0,
		RequiredConfs:   m.requiredConfs,
		Status:          StatusPending,
		CreatedAt:       now,
	}
	m.records = append(m.records, record)
}

// checkConfirmations 更新确认数，达到阈值后入账
func (m *Monitor) checkConfirmations(ctx context.Context, blockNum uint64, currentBlock uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, r := range m.records {
		if r.Status != StatusPending {
			continue
		}
		// 从交易所在块到当前块的差
		confs := currentBlock - blockNum + 1
		if confs > r.Confirmations {
			r.Confirmations = confs
		}
		if r.Confirmations >= r.RequiredConfs && r.Status == StatusPending {
			r.Status = StatusConfirmed
			now := time.Now()
			r.ConfirmedAt = &now

			if m.onCredit != nil {
				m.onCredit(ctx, r)
			}

			// 归集
			if m.onCollect != nil && r.Amount.GreaterThan(decimal.Zero) {
				txHash, err := m.onCollect(ctx, r)
				if err == nil {
					r.CollectedTxHash = txHash
					r.Status = StatusCollected
				}
			}
		}
	}
}

// GetRecords 获取充值记录
func (m *Monitor) GetRecords(userID int64, limit int) []*Record {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []*Record
	for i := len(m.records) - 1; i >= 0 && len(result) < limit; i-- {
		if userID <= 0 || m.records[i].UserID == userID {
			result = append(result, m.records[i])
		}
	}
	return result
}
