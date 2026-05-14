// Package wallet 多链钱包服务。
//
// 职责：地址管理、充值监控、提现处理、冷热钱包隔离
package wallet

import (
	"context"
	"fmt"
	"sync"

	"github.com/easonspring/web3-exchange/internal/common/types"
	"github.com/easonspring/web3-exchange/internal/wallet/chain"
	"github.com/easonspring/web3-exchange/internal/wallet/deposit"
	"github.com/easonspring/web3-exchange/internal/wallet/hd"
	"github.com/easonspring/web3-exchange/internal/wallet/withdraw"
)

// Service 钱包服务
type Service struct {
	mu         sync.RWMutex
	managers   map[string]*hd.Manager    // chainID → HD wallet
	adapters   map[string]chain.Adapter  // chainID → adapter
	addressMap map[string]int64          // address → userID
	userAddr   map[int64]map[string]string // userID → {chainID → address}

	depositMonitors  []*deposit.Monitor
	withdrawProcessor *withdraw.Processor
}

// NewService 创建钱包服务
func NewService(adapters map[string]chain.Adapter) *Service {
	svc := &Service{
		managers:   make(map[string]*hd.Manager),
		adapters:   adapters,
		addressMap: make(map[string]int64),
		userAddr:   make(map[int64]map[string]string),
	}
	// 初始化支持的链（即使未注册 adapter 也创建 HD 管理器）
	supportedChains := []string{"ETH", "BSC", "ARBITRUM"}
	for _, cid := range supportedChains {
		svc.managers[cid] = hd.NewManager([]byte("seed-"+cid), 60)
	}
	// 注册外部传入的 adapter
	for chainID := range adapters {
		if _, ok := svc.managers[chainID]; !ok {
			svc.managers[chainID] = hd.NewManager([]byte("seed-"+chainID), 60)
		}
	}
	return svc
}

func (s *Service) GenerateAddress(ctx context.Context, userID int64, chainID types.ChainID, currency string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.userAddr[userID]; !ok {
		s.userAddr[userID] = make(map[string]string)
	}
	if addr, ok := s.userAddr[userID][string(chainID)]; ok {
		return addr, nil
	}

	manager, ok := s.managers[string(chainID)]
	if !ok {
		return "", fmt.Errorf("unsupported chain: %s", chainID)
	}

	key, err := manager.DeriveNext()
	if err != nil {
		return "", fmt.Errorf("derive address: %w", err)
	}

	s.addressMap[key.Address] = userID
	s.userAddr[userID][string(chainID)] = key.Address
	return key.Address, nil
}

func (s *Service) GetAddress(ctx context.Context, userID int64, chainID types.ChainID) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	addr, ok := s.userAddr[userID][string(chainID)]
	if !ok {
		return "", fmt.Errorf("no address for user %d on chain %s", userID, chainID)
	}
	return addr, nil
}

func (s *Service) ValidateAddress(ctx context.Context, address string, chainID types.ChainID) bool {
	// 基本格式校验：0x 开头 + 42 位长度（ETH 系列）
	if len(address) != 42 || address[:2] != "0x" {
		return false
	}
	return true
}

// SetDepositMonitor 设置充值监控器
func (s *Service) SetDepositMonitor(m *deposit.Monitor) {
	s.depositMonitors = append(s.depositMonitors, m)
}

// SetWithdrawProcessor 设置提现处理器
func (s *Service) SetWithdrawProcessor(p *withdraw.Processor) {
	s.withdrawProcessor = p
}

// GetDepositAddresses 实现 deposit.AddressProvider 接口
func (s *Service) GetDepositAddresses(ctx context.Context, chainID string) (map[string]int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]int64)
	for addr, uid := range s.addressMap {
		_ = uid
		// 简化：根据 chainID 过滤地址（生产环境需记录每个地址对应的链）
		result[addr] = uid
	}
	return result, nil
}
