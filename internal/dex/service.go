// Package dex DEX 模式服务。
package dex

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/dex/amm"
	"github.com/easonspring/web3-exchange/internal/dex/settlement"
)

// Service DEX 服务
type Service struct {
	poolManager    *amm.PoolManager
	batchCollector *settlement.BatchCollector
}

func NewService(pm *amm.PoolManager, bc *settlement.BatchCollector) *Service {
	return &Service{poolManager: pm, batchCollector: bc}
}

func (s *Service) CreatePool(symbol, tokenA, tokenB string, feeRate decimal.Decimal) (*amm.Pool, error) {
	return s.poolManager.CreatePool(symbol, tokenA, tokenB, feeRate)
}

func (s *Service) GetPool(poolID int64) (*amm.Pool, error) {
	return s.poolManager.GetPool(poolID)
}

func (s *Service) AddLiquidity(poolID int64, amountA, amountB decimal.Decimal) (decimal.Decimal, error) {
	return s.poolManager.AddLiquidity(poolID, amountA, amountB)
}

func (s *Service) RemoveLiquidity(poolID int64, lpAmount decimal.Decimal) (decimal.Decimal, decimal.Decimal, error) {
	return s.poolManager.RemoveLiquidity(poolID, lpAmount)
}

func (s *Service) Swap(poolID int64, fromToken, toToken string, amount, minReceived decimal.Decimal) (decimal.Decimal, error) {
	return s.poolManager.Swap(poolID, fromToken, toToken, amount, minReceived)
}

// SubmitTrades 批量提交成交到链上结算
func (s *Service) SubmitTrades(ctx context.Context, trades []*settlement.TradeProof) error {
	for _, t := range trades {
		if err := s.batchCollector.AddTrade(ctx, t); err != nil {
			return fmt.Errorf("add trade to batch: %w", err)
		}
	}
	return s.batchCollector.Flush(ctx)
}
