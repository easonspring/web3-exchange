// Package crosschain 多链资产统一管理。
//
// 职责：
//   跨链充提抽象、多币种统一视图、资金池均衡调度
package crosschain

import (
	"context"
	"fmt"
	"sync"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/wallet/chain"
)

// AssetBalance 链上资产视图
type AssetBalance struct {
	ChainID   string          `json:"chain_id"`
	Currency  string          `json:"currency"`
	Total     decimal.Decimal `json:"total"`
	Locked    decimal.Decimal `json:"locked"`
	Available decimal.Decimal `json:"available"`
}

// ChainState 链状态
type ChainState struct {
	ChainID    string `json:"chain_id"`
	IsActive   bool   `json:"is_active"`
	BlockNum   uint64 `json:"block_num"`
	GasPrice   string `json:"gas_price"`
	TxPoolSize int    `json:"tx_pool_size"`
}

// TransferRequest 跨链转账请求
type TransferRequest struct {
	FromChain string `json:"from_chain"`
	ToChain   string `json:"to_chain"`
	Currency  string `json:"currency"`
	Amount    decimal.Decimal `json:"amount"`
	FromAddr  string `json:"from_addr"`
	ToAddr    string `json:"to_addr"`
}

// AssetManager 多链资产管理器
type AssetManager struct {
	mu       sync.RWMutex
	adapters map[string]chain.Adapter // chainID → adapter
	balances map[string]map[string]*AssetBalance // chainID → currency → balance
	hotWalletAddr string
}

func NewAssetManager(adapters map[string]chain.Adapter, hotWalletAddr string) *AssetManager {
	return &AssetManager{
		adapters:      adapters,
		balances:      make(map[string]map[string]*AssetBalance),
		hotWalletAddr: hotWalletAddr,
	}
}

// GetUnifiedBalance 获取跨链统一余额视图
func (m *AssetManager) GetUnifiedBalance(ctx context.Context, currency string) []*AssetBalance {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*AssetBalance
	for chainID, chainBalances := range m.balances {
		if bal, ok := chainBalances[currency]; ok {
			result = append(result, bal)
		}
		_ = chainID
	}
	return result
}

// RefreshBalance 刷新某个链上某个币种的余额
func (m *AssetManager) RefreshBalance(ctx context.Context, chainID, currency string) (*AssetBalance, error) {
	adapter, ok := m.adapters[chainID]
	if !ok {
		return nil, fmt.Errorf("unsupported chain: %s", chainID)
	}

	total, err := adapter.GetBalance(ctx, m.hotWalletAddr, currency)
	if err != nil {
		return nil, fmt.Errorf("get balance: %w", err)
	}

	bal := &AssetBalance{
		ChainID:   chainID,
		Currency:  currency,
		Total:     chain.ToDecimals(total, 18),
		Available: chain.ToDecimals(total, 18),
	}

	m.mu.Lock()
	if m.balances[chainID] == nil {
		m.balances[chainID] = make(map[string]*AssetBalance)
	}
	m.balances[chainID][currency] = bal
	m.mu.Unlock()

	return bal, nil
}

// Rebalance 资金池均衡调度
// 将资金从富裕链转移到短缺链
func (m *AssetManager) Rebalance(ctx context.Context, currency string, targets map[string]decimal.Decimal) ([]*TransferRequest, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var transfers []*TransferRequest
	for chainID, targetBal := range targets {
		currentBal := decimal.Zero
		if b, ok := m.balances[chainID]; ok {
			if bal, ok := b[currency]; ok {
				currentBal = bal.Available
			}
		}

		shortfall := targetBal.Sub(currentBal)
		if shortfall.IsPositive() {
			// 需要从其他链调度
			sourceChain := m.findSourceChain(currency, shortfall)
			if sourceChain != "" {
				transfers = append(transfers, &TransferRequest{
					FromChain: sourceChain,
					ToChain:   chainID,
					Currency:  currency,
					Amount:    shortfall,
				})
			}
		}
	}
	return transfers, nil
}

// findSourceChain 查找有充足资金的链
func (m *AssetManager) findSourceChain(currency string, need decimal.Decimal) string {
	for chainID, bals := range m.balances {
		if bal, ok := bals[currency]; ok {
			if bal.Available.GreaterThanOrEqual(need) {
				return chainID
			}
		}
		_ = chainID
	}
	return ""
}

// GetSupportedChains 获取支持的链列表
func (m *AssetManager) GetSupportedChains() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var chains []string
	for cid := range m.adapters {
		chains = append(chains, cid)
	}
	return chains
}

// EstimateCrossChainFee 估算跨链转账费用
func (m *AssetManager) EstimateCrossChainFee(ctx context.Context, fromChain, toChain, currency string, amount decimal.Decimal) (decimal.Decimal, error) {
	adapter, ok := m.adapters[fromChain]
	if !ok {
		return decimal.Zero, fmt.Errorf("unsupported chain: %s", fromChain)
	}
	gas, err := adapter.EstimateGas(ctx, m.hotWalletAddr, m.hotWalletAddr, "")
	if err != nil {
		return decimal.Zero, err
	}
	return chain.ToDecimals(gas, 18), nil
}
