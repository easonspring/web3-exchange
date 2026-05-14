// Package risk 风控系统模块接口与实现。
package risk

import (
	"context"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/risk/liquidate"
	"github.com/easonspring/web3-exchange/internal/risk/rules"
)

// Service 风控服务
type Service struct {
	ruleEngine   *rules.Engine
	liquidator   *liquidate.Engine
}

func NewService(ruleEngine *rules.Engine, liquidator *liquidate.Engine) *Service {
	return &Service{
		ruleEngine:   ruleEngine,
		liquidator:   liquidator,
	}
}

// CheckOrder 事前下单风控
func (s *Service) CheckOrder(ctx context.Context, userID int64, symbol, side string, price, qty decimal.Decimal) *rules.RuleResult {
	return s.ruleEngine.CheckOrder(ctx, userID, symbol, side, price, qty)
}

// CheckWithdraw 提现风控
func (s *Service) CheckWithdraw(ctx context.Context, userID int64, currency, amount string) *rules.RuleResult {
	return s.ruleEngine.CheckWithdraw(ctx, userID, currency, amount)
}

// CheckLiquidation 检查并执行强平
func (s *Service) CheckLiquidation(ctx context.Context, userID int64, markPrice decimal.Decimal) (*liquidate.LiquidationResult, error) {
	return s.liquidator.CheckAndLiquidate(ctx, userID, markPrice)
}

// ScanLiquidation 全量扫描强平
func (s *Service) ScanLiquidation(ctx context.Context, markPrices map[string]decimal.Decimal) []*liquidate.LiquidationResult {
	return s.liquidator.ScanAll(ctx, markPrices)
}

// GetRiskEvents 获取风控事件
func (s *Service) GetRiskEvents(userID int64, limit int) []*rules.Event {
	return s.ruleEngine.GetEvents(userID, limit)
}

// AddRule 添加风控规则
func (s *Service) AddRule(r *rules.Rule) {
	s.ruleEngine.AddRule(r)
}
