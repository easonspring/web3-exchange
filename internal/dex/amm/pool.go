// Package amm 自动化做市商 (Constant Product AMM)。
//
// 公式: x * y = k
//  x: token_a 储备量, y: token_b 储备量, k: 常数
package amm

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// Pool 流动性池
type Pool struct {
	ID        int64
	Symbol    string
	TokenA    string
	TokenB    string
	ReserveA  decimal.Decimal
	ReserveB  decimal.Decimal
	FeeRate   decimal.Decimal
	TotalLP   decimal.Decimal // LP token 总供应量
	CreatedAt time.Time
	UpdatedAt time.Time
}

// PoolManager AMM 池管理器
type PoolManager struct {
	mu    sync.RWMutex
	pools map[int64]*Pool
	seq   int64
}

func NewPoolManager() *PoolManager {
	return &PoolManager{pools: make(map[int64]*Pool), seq: 0}
}

// CreatePool 创建流动性池
func (m *PoolManager) CreatePool(symbol, tokenA, tokenB string, feeRate decimal.Decimal) (*Pool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	pool := &Pool{
		ID: m.seq, Symbol: symbol, TokenA: tokenA, TokenB: tokenB,
		ReserveA: decimal.Zero, ReserveB: decimal.Zero,
		FeeRate: feeRate, TotalLP: decimal.Zero,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	m.pools[pool.ID] = pool
	return pool, nil
}

// GetPool 获取池子
func (m *PoolManager) GetPool(poolID int64) (*Pool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	pool, ok := m.pools[poolID]
	if !ok {
		return nil, fmt.Errorf("pool %d not found", poolID)
	}
	return pool, nil
}

// AddLiquidity 添加流动性
// returns (lpAmount, error)
func (m *PoolManager) AddLiquidity(poolID int64, amountA, amountB decimal.Decimal) (decimal.Decimal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	pool, ok := m.pools[poolID]
	if !ok {
		return decimal.Zero, fmt.Errorf("pool not found")
	}
	if amountA.IsNegative() || amountB.IsNegative() {
		return decimal.Zero, fmt.Errorf("amount must be positive")
	}

	var lpAmount decimal.Decimal
	if pool.TotalLP.IsZero() {
		// 初始流动性：LP = sqrt(amountA * amountB)
		sqrtVal := sqrtDecimal(amountA.Mul(amountB))
		lpAmount = sqrtVal
		pool.ReserveA = amountA
		pool.ReserveB = amountB
	} else {
		// 按比例添加
		ratioA := amountA.Div(pool.ReserveA)
		ratioB := amountB.Div(pool.ReserveB)
		ratio := decimal.Min(ratioA, ratioB)
		lpAmount = pool.TotalLP.Mul(ratio)
		pool.ReserveA = pool.ReserveA.Add(amountA)
		pool.ReserveB = pool.ReserveB.Add(amountB)
	}

	pool.TotalLP = pool.TotalLP.Add(lpAmount)
	pool.UpdatedAt = time.Now()
	return lpAmount, nil
}

// RemoveLiquidity 移除流动性
func (m *PoolManager) RemoveLiquidity(poolID int64, lpAmount decimal.Decimal) (amountA, amountB decimal.Decimal, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	pool, ok := m.pools[poolID]
	if !ok {
		return decimal.Zero, decimal.Zero, fmt.Errorf("pool not found")
	}
	if lpAmount.GreaterThan(pool.TotalLP) {
		return decimal.Zero, decimal.Zero, fmt.Errorf("insufficient LP tokens")
	}

	ratio := lpAmount.Div(pool.TotalLP)
	amountA = pool.ReserveA.Mul(ratio)
	amountB = pool.ReserveB.Mul(ratio)

	pool.ReserveA = pool.ReserveA.Sub(amountA)
	pool.ReserveB = pool.ReserveB.Sub(amountB)
	pool.TotalLP = pool.TotalLP.Sub(lpAmount)
	pool.UpdatedAt = time.Now()
	return
}

// Swap 交换 (exact input, minimum output)
// fromToken: 输入币种, toToken: 输出币种, amount: 输入数量, minReceived: 最小接收数量
func (m *PoolManager) Swap(poolID int64, fromToken, toToken string, amount, minReceived decimal.Decimal) (output decimal.Decimal, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	pool, ok := m.pools[poolID]
	if !ok {
		return decimal.Zero, fmt.Errorf("pool not found")
	}

	var inputReserve, outputReserve decimal.Decimal
	if fromToken == pool.TokenA && toToken == pool.TokenB {
		inputReserve = pool.ReserveA
		outputReserve = pool.ReserveB
	} else if fromToken == pool.TokenB && toToken == pool.TokenA {
		inputReserve = pool.ReserveB
		outputReserve = pool.ReserveA
	} else {
		return decimal.Zero, fmt.Errorf("invalid token pair")
	}

	if amount.GreaterThanOrEqual(inputReserve) {
		return decimal.Zero, fmt.Errorf("insufficient liquidity")
	}

	// x * y = k
	// 扣除手续费
	amountWithFee := amount.Mul(decimal.NewFromInt(1).Sub(pool.FeeRate))
	// 新 k = (inputReserve + amount) * (outputReserve - output)
	// output = outputReserve - (k / (inputReserve + amountWithFee))
	k := inputReserve.Mul(outputReserve)
	newInputReserve := inputReserve.Add(amountWithFee)
	newOutputReserve := k.Div(newInputReserve)
	output = outputReserve.Sub(newOutputReserve)

	if output.LessThan(minReceived) {
		return decimal.Zero, fmt.Errorf("slippage too high: got %s, min %s", output.String(), minReceived.String())
	}

	// 更新储备
	if fromToken == pool.TokenA {
		pool.ReserveA = pool.ReserveA.Add(amount)
		pool.ReserveB = pool.ReserveB.Sub(output)
	} else {
		pool.ReserveB = pool.ReserveB.Add(amount)
		pool.ReserveA = pool.ReserveA.Sub(output)
	}
	pool.UpdatedAt = time.Now()

	return output, nil
}

// GetOutputEstimate 估算输出数量（不含手续费）
func (m *PoolManager) GetOutputEstimate(poolID int64, fromToken, toToken string, amount decimal.Decimal) (decimal.Decimal, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	pool, ok := m.pools[poolID]
	if !ok {
		return decimal.Zero, fmt.Errorf("pool not found")
	}

	var inputReserve, outputReserve decimal.Decimal
	if fromToken == pool.TokenA && toToken == pool.TokenB {
		inputReserve = pool.ReserveA
		outputReserve = pool.ReserveB
	} else if fromToken == pool.TokenB && toToken == pool.TokenA {
		inputReserve = pool.ReserveB
		outputReserve = pool.ReserveA
	} else {
		return decimal.Zero, fmt.Errorf("invalid token pair")
	}

	amountWithFee := amount.Mul(decimal.NewFromInt(1).Sub(pool.FeeRate))
	k := inputReserve.Mul(outputReserve)
	newInputReserve := inputReserve.Add(amountWithFee)
	newOutputReserve := k.Div(newInputReserve)
	return outputReserve.Sub(newOutputReserve), nil
}

// sqrtDecimal 计算 decimal 的平方根（牛顿法）
func sqrtDecimal(d decimal.Decimal) decimal.Decimal {
	if d.IsZero() {
		return decimal.Zero
	}
	x := d
	for i := 0; i < 100; i++ {
		prev := x
		x = x.Add(d.Div(x)).Div(decimal.NewFromInt(2))
		if x.Sub(prev).Abs().LessThan(decimal.NewFromFloat(1e-18)) {
			break
		}
	}
	return x
}

// sqrtDecimal 的备用实现（使用 math.Sqrt 近似）
func _sqrtApprox(d decimal.Decimal) decimal.Decimal {
	f, _ := d.Float64()
	result := math.Sqrt(f)
	return decimal.NewFromFloat(result)
}
