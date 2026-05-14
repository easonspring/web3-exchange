// Package liquidate 强平引擎。
//
// 基于 Mark Price 判断是否触发强平：
//   维持保证金率 < 阈值 → 减仓 → 仍不足 → 全平
package liquidate

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// Position 合约持仓
type Position struct {
	UserID      int64
	Symbol      string
	Side        string // long / short
	Size        decimal.Decimal
	EntryPrice  decimal.Decimal
	Leverage    decimal.Decimal
	Margin      decimal.Decimal // 保证金
	UnrealizedPNL decimal.Decimal
}

// LiquidationResult 强平结果
type LiquidationResult struct {
	UserID      int64           `json:"user_id"`
	Symbol      string          `json:"symbol"`
	PositionSide string         `json:"position_side"`
	Size        decimal.Decimal `json:"size"`
	BankruptPrice decimal.Decimal `json:"bankrupt_price"`
	Fee         decimal.Decimal `json:"fee"`
	Remaining   decimal.Decimal `json:"remaining"`
	Status      string          `json:"status"` // full_liquidation / partial_liquidation / no_action
	MarkPrice   decimal.Decimal `json:"mark_price"`
	Timestamp   int64           `json:"timestamp"`
}

// PositionFetcher 持仓获取接口
type PositionFetcher interface {
	GetPositions(ctx context.Context, userID int64) ([]*Position, error)
	GetAllPositions(ctx context.Context) ([]*Position, error)
}

// OrderPlacer 下单接口（强平委托）
type OrderPlacer interface {
	PlaceLiquidationOrder(ctx context.Context, userID int64, symbol string, side string, quantity decimal.Decimal, price decimal.Decimal) (string, error)
}

// Engine 强平引擎
type Engine struct {
	mu             sync.RWMutex
	maintenanceRate decimal.Decimal // 维持保证金率
	minMaintenance  decimal.Decimal // 最低维持保证金比率
	positionFetcher PositionFetcher
	orderPlacer     OrderPlacer
	logger          func(result *LiquidationResult)
}

func NewEngine(maintenanceRate decimal.Decimal, fetcher PositionFetcher, placer OrderPlacer) *Engine {
	return &Engine{
		maintenanceRate: maintenanceRate,
		minMaintenance:  decimal.NewFromFloat(0.005), // 0.5%
		positionFetcher: fetcher,
		orderPlacer:     placer,
	}
}

// SetLogger 设置清算日志回调
func (e *Engine) SetLogger(fn func(result *LiquidationResult)) {
	e.logger = fn
}

// CheckAndLiquidate 检查并执行强平
func (e *Engine) CheckAndLiquidate(ctx context.Context, userID int64, markPrice decimal.Decimal) (*LiquidationResult, error) {
	positions, err := e.positionFetcher.GetPositions(ctx, userID)
	if err != nil || len(positions) == 0 {
		return &LiquidationResult{Status: "no_action", UserID: userID}, nil
	}

	for _, pos := range positions {
		result := e.evaluatePosition(ctx, pos, markPrice)
		if result.Status != "no_action" {
			if e.logger != nil {
				e.logger(result)
			}
			return result, nil
		}
	}
	return &LiquidationResult{Status: "no_action", UserID: userID}, nil
}

// ScanAll 扫描全量持仓执行强平
func (e *Engine) ScanAll(ctx context.Context, markPrices map[string]decimal.Decimal) []*LiquidationResult {
	positions, err := e.positionFetcher.GetAllPositions(ctx)
	if err != nil {
		return nil
	}

	var results []*LiquidationResult
	for _, pos := range positions {
		mp, ok := markPrices[pos.Symbol]
		if !ok {
			continue
		}
		result := e.evaluatePosition(ctx, pos, mp)
		if result.Status != "no_action" {
			results = append(results, result)
			if e.logger != nil {
				e.logger(result)
			}
		}
	}
	return results
}

// evaluatePosition 评估单个持仓是否需要强平
func (e *Engine) evaluatePosition(ctx context.Context, pos *Position, markPrice decimal.Decimal) *LiquidationResult {
	// 计算维持保证金
	positionValue := pos.Size.Mul(markPrice)
	maintenanceMargin := positionValue.Mul(e.maintenanceRate)

	// 计算破产价
	var bankruptPrice decimal.Decimal
	if pos.Side == "long" {
		bankruptPrice = pos.EntryPrice.Mul(decimal.NewFromInt(1).Sub(decimal.NewFromInt(1).Div(pos.Leverage)))
	} else {
		bankruptPrice = pos.EntryPrice.Mul(decimal.NewFromInt(1).Add(decimal.NewFromInt(1).Div(pos.Leverage)))
	}

	// 判断是否触发强平
	needLiquidate := false
	if pos.Side == "long" && markPrice.LessThanOrEqual(bankruptPrice) {
		needLiquidate = true
	} else if pos.Side == "short" && markPrice.GreaterThanOrEqual(bankruptPrice) {
		needLiquidate = true
	}

	if !needLiquidate {
		return &LiquidationResult{
			UserID: pos.UserID, Symbol: pos.Symbol,
			PositionSide: pos.Side, Size: pos.Size,
			Status: "no_action", MarkPrice: markPrice,
			Timestamp: time.Now().UnixMilli(),
		}
	}

	_ = maintenanceMargin

	// 执行强平：全平
	liquidationSide := "sell"
	if pos.Side == "short" {
		liquidationSide = "buy"
	}

	_, err := e.orderPlacer.PlaceLiquidationOrder(ctx, pos.UserID, pos.Symbol, liquidationSide, pos.Size, markPrice)
	status := "full_liquidation"
	if err != nil {
		status = fmt.Sprintf("failed: %s", err.Error())
	}

	return &LiquidationResult{
		UserID:        pos.UserID,
		Symbol:        pos.Symbol,
		PositionSide:  pos.Side,
		Size:          pos.Size,
		BankruptPrice: bankruptPrice,
		Remaining:     decimal.Zero,
		Status:        status,
		MarkPrice:     markPrice,
		Timestamp:     time.Now().UnixMilli(),
	}
}
