// Package settlement ModeB 链下撮合 + 链上结算。
//
// ModeB 信任模型：
//   CEX: 资产托管 + 链下撮合（信任交易所）
//   DEX: 自托管 + 链上撮合（信任合约）
//   ModeB: 链下撮合 + 链上批量结算（平衡性能与信任）
package settlement

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/common/types"
)

// BatchSettlement 批量结算批次
type BatchSettlement struct {
	ID         int64           `json:"id"`
	BlockNum   uint64          `json:"block_num"`   // 提交到的区块
	TxHash     string          `json:"tx_hash"`     // 链上交易哈希
	Trades     []*TradeProof   `json:"trades"`      // 成交证明
	MerkleRoot string          `json:"merkle_root"` // Merkle 根
	Status     string          `json:"status"`      // pending / submitted / confirmed
	BatchTime  time.Time       `json:"batch_time"`
	SubmitTime time.Time       `json:"submit_time,omitempty"`
}

// TradeProof 成交证明（用于链上验证）
type TradeProof struct {
	TradeID    string          `json:"trade_id"`
	TakerOrder string          `json:"taker_order"`
	MakerOrder string          `json:"maker_order"`
	Symbol     string          `json:"symbol"`
	Price      decimal.Decimal `json:"price"`
	Quantity   decimal.Decimal `json:"quantity"`
	TakerFee   decimal.Decimal `json:"taker_fee"`
	MakerFee   decimal.Decimal `json:"maker_fee"`
	TradeTime  int64           `json:"trade_time"`
}

// BatchCollector 批量收集 & 提交器
type BatchCollector struct {
	mu           sync.Mutex
	batches      []*BatchSettlement
	batchSize    int
	batchTimeout time.Duration
	seq          int64

	currentBatch []*TradeProof
	lastFlush    time.Time

	submitHandler func(ctx context.Context, batch *BatchSettlement) (string, error)
}

// NewBatchCollector 创建批量收集器
func NewBatchCollector(batchSize int, batchTimeout time.Duration, submitFn func(ctx context.Context, batch *BatchSettlement) (string, error)) *BatchCollector {
	return &BatchCollector{
		batches:       make([]*BatchSettlement, 0),
		batchSize:     batchSize,
		batchTimeout:  batchTimeout,
		lastFlush:     time.Now(),
		currentBatch:  make([]*TradeProof, 0),
		submitHandler: submitFn,
	}
}

// AddTrade 添加成交到当前批次
func (bc *BatchCollector) AddTrade(ctx context.Context, trade *TradeProof) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	bc.currentBatch = append(bc.currentBatch, trade)

	if len(bc.currentBatch) >= bc.batchSize {
		return bc.flush(ctx)
	}
	if time.Since(bc.lastFlush) >= bc.batchTimeout && len(bc.currentBatch) > 0 {
		return bc.flush(ctx)
	}
	return nil
}

// Flush 强制提交当前批次
func (bc *BatchCollector) Flush(ctx context.Context) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	if len(bc.currentBatch) == 0 {
		return nil
	}
	return bc.flush(ctx)
}

// flush 内部提交流程
func (bc *BatchCollector) flush(ctx context.Context) error {
	bc.seq++
	batch := &BatchSettlement{
		ID:        bc.seq,
		Trades:    bc.currentBatch,
		Status:    "pending",
		BatchTime: time.Now(),
	}
	batch.MerkleRoot = bc.computeMerkleRoot(batch.Trades)

	if bc.submitHandler != nil {
		txHash, err := bc.submitHandler(ctx, batch)
		if err != nil {
			return fmt.Errorf("submit batch: %w", err)
		}
		batch.TxHash = txHash
		batch.Status = "submitted"
		batch.SubmitTime = time.Now()
	}

	bc.batches = append(bc.batches, batch)
	bc.currentBatch = make([]*TradeProof, 0)
	bc.lastFlush = time.Now()
	return nil
}

// computeMerkleRoot 计算 Merkle 树根（简化实现）
func (bc *BatchCollector) computeMerkleRoot(trades []*TradeProof) string {
	if len(trades) == 0 {
		return "0x0"
	}
	// 生产环境使用 Merkle 树库
	// 这里简化：对所有 trade_id 做 hash 串联
	var combined string
	for _, t := range trades {
		combined += t.TradeID
	}
	return fmt.Sprintf("0x%x", []byte(combined))
}

// GetBatches 获取已提交的批次
func (bc *BatchCollector) GetBatches(limit int) []*BatchSettlement {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	if limit <= 0 || limit > len(bc.batches) {
		limit = len(bc.batches)
	}
	result := make([]*BatchSettlement, limit)
	copy(result, bc.batches[len(bc.batches)-limit:])
	return result
}

// OnChainVerifier 链上结算验证器接口
type OnChainVerifier interface {
	VerifySettlement(ctx context.Context, txHash string, trades []*types.Trade) (bool, error)
}

// ZKVerifier ZK 证明验证接口（预留）
type ZKVerifier interface {
	GenerateProof(ctx context.Context, trades []*types.Trade, orderbookSnapshot []byte) ([]byte, error)
	VerifyProof(ctx context.Context, proof, publicInput []byte) (bool, error)
}
