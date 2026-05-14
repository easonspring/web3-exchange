// Package rules 风控规则引擎。
//
// 三层风控：
//   事前：下单检查、余额检查、限价检查
//   事中：大额预警、自成交防护、频繁撤单检测
//   事后：Mark Price 清算、强平、敞口管理
package rules

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// RiskLevel 风险等级
type RiskLevel int8

const (
	RiskLow    RiskLevel = 0
	RiskMedium RiskLevel = 1
	RiskHigh   RiskLevel = 2
)

// Action 风控动作
type Action string

const (
	ActionAllow       Action = "allow"
	ActionReject      Action = "reject"
	ActionManualReview Action = "manual_review"
)

// RuleType 规则类型
type RuleType string

const (
	RuleOrderVolume   RuleType = "order_volume"    // 订单量限制
	RuleOrderRate     RuleType = "order_rate"      // 下单频率
	RuleWithdrawLimit RuleType = "withdraw_limit"   // 提现限额
	RulePriceDeviation RuleType = "price_deviation" // 价格偏离
	RuleSelfTrade     RuleType = "self_trade"       // 自成交防护
	RuleNetExposure   RuleType = "net_exposure"     // 净敞口
)

// Rule 风控规则
type Rule struct {
	ID        int64             `json:"id"`
	Name      string            `json:"name"`
	Type      RuleType          `json:"type"`
	Params    map[string]interface{} `json:"params"`
	Enabled   bool              `json:"enabled"`
	Priority  int               `json:"priority"`
}

// RuleResult 规则评估结果
type RuleResult struct {
	Passed   bool             `json:"passed"`
	Level    RiskLevel        `json:"level"`
	Action   Action           `json:"action"`
	Message  string           `json:"message,omitempty"`
}

// Event 风控事件
type Event struct {
	ID         int64     `json:"id"`
	EventType  string    `json:"event_type"`
	UserID     int64     `json:"user_id"`
	Level      RiskLevel `json:"level"`
	RuleID     int64     `json:"rule_id,omitempty"`
	Detail     string    `json:"detail"`
	Action     Action    `json:"action"`
	CreatedAt  time.Time `json:"created_at"`
}

// Engine 规则引擎
type Engine struct {
	mu       sync.RWMutex
	rules    []*Rule
	ruleSeq  int64

	eventsMu sync.Mutex
	events   []*Event
	eventSeq int64

	rateMu       sync.Mutex
	rateCounters map[string]*rateCounter
}

type rateCounter struct {
	count    int
	window   time.Duration
	firstHit time.Time
}

func NewEngine() *Engine {
	return &Engine{
		rules:        make([]*Rule, 0),
		events:       make([]*Event, 0),
		rateCounters: make(map[string]*rateCounter),
	}
}

func (e *Engine) AddRule(r *Rule) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.ruleSeq++
	r.ID = e.ruleSeq
	e.rules = append(e.rules, r)
}

// CheckOrder 事前下单风控检查
func (e *Engine) CheckOrder(ctx context.Context, userID int64, symbol string, side string, price, quantity decimal.Decimal) *RuleResult {
	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, r := range e.rules {
		if !r.Enabled {
			continue
		}
		result := e.evaluateRule(r, userID, symbol, price, quantity)
		if !result.Passed {
			e.logEvent(userID, "order", result.Level, r.ID, result.Message, result.Action)
			return result
		}
	}
	return &RuleResult{Passed: true, Level: RiskLow, Action: ActionAllow}
}

// CheckWithdraw 提现风控检查
func (e *Engine) CheckWithdraw(ctx context.Context, userID int64, currency, amount string) *RuleResult {
	amt, _ := decimal.NewFromString(amount)
	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, r := range e.rules {
		if !r.Enabled || r.Type != RuleWithdrawLimit {
			continue
		}
		limitStr, _ := r.Params["max_amount"].(string)
		if limitStr == "" {
			continue
		}
		limit, _ := decimal.NewFromString(limitStr)
		if amt.GreaterThan(limit) {
			msg := fmt.Sprintf("withdraw %s exceeds limit %s", amt.String(), limit.String())
			e.logEvent(userID, "withdraw", RiskMedium, r.ID, msg, ActionManualReview)
			return &RuleResult{Passed: false, Level: RiskMedium, Action: ActionManualReview, Message: msg}
		}
	}
	return &RuleResult{Passed: true, Level: RiskLow, Action: ActionAllow}
}

// evaluateRule 评估单条规则
func (e *Engine) evaluateRule(r *Rule, userID int64, symbol string, price, quantity decimal.Decimal) *RuleResult {
	switch r.Type {
	case RuleOrderVolume:
		return e.checkOrderVolume(r, userID, quantity)
	case RuleOrderRate:
		return e.checkOrderRate(r, userID)
	case RulePriceDeviation:
		return e.checkPriceDeviation(r, symbol, price)
	case RuleSelfTrade:
		return e.checkSelfTrade(r, userID)
	default:
		return &RuleResult{Passed: true, Level: RiskLow, Action: ActionAllow}
	}
}

func (e *Engine) checkOrderVolume(r *Rule, userID int64, quantity decimal.Decimal) *RuleResult {
	maxStr, _ := r.Params["max_quantity"].(string)
	if maxStr == "" {
		return &RuleResult{Passed: true, Level: RiskLow, Action: ActionAllow}
	}
	max, _ := decimal.NewFromString(maxStr)
	if quantity.GreaterThan(max) {
		return &RuleResult{
			Passed: false, Level: RiskMedium, Action: ActionReject,
			Message: fmt.Sprintf("order quantity %s exceeds max %s", quantity.String(), max.String()),
		}
	}
	return &RuleResult{Passed: true, Level: RiskLow, Action: ActionAllow}
}

func (e *Engine) checkOrderRate(r *Rule, userID int64) *RuleResult {
	windowSec, _ := r.Params["window_seconds"].(float64)
	maxCount, _ := r.Params["max_count"].(float64)

	key := fmt.Sprintf("rate:%d", userID)
	now := time.Now()

	e.rateMu.Lock()
	defer e.rateMu.Unlock()

	rc, exists := e.rateCounters[key]
	if !exists || now.Sub(rc.firstHit) > time.Duration(windowSec)*time.Second {
		e.rateCounters[key] = &rateCounter{
			count: 1, window: time.Duration(windowSec) * time.Second, firstHit: now,
		}
		return &RuleResult{Passed: true, Level: RiskLow, Action: ActionAllow}
	}

	rc.count++
	if rc.count > int(maxCount) {
		return &RuleResult{
			Passed: false, Level: RiskMedium, Action: ActionReject,
			Message: fmt.Sprintf("order rate exceeded: %d/%d per %.0fs", rc.count, int(maxCount), windowSec),
		}
	}
	return &RuleResult{Passed: true, Level: RiskLow, Action: ActionAllow}
}

func (e *Engine) checkPriceDeviation(r *Rule, symbol string, price decimal.Decimal) *RuleResult {
	// 需要 Index Price 支撑，此处简化只做格式校验
	if price.IsNegative() || price.IsZero() {
		return &RuleResult{
			Passed: false, Level: RiskHigh, Action: ActionReject,
			Message: "invalid price",
		}
	}
	return &RuleResult{Passed: true, Level: RiskLow, Action: ActionAllow}
}

func (e *Engine) checkSelfTrade(r *Rule, userID int64) *RuleResult {
	// 自成交防护：同一用户的买卖订单不能撮合
	// 撮合引擎层面已在 maker/taker 上做了用户 ID 校验
	return &RuleResult{Passed: true, Level: RiskLow, Action: ActionAllow}
}

func (e *Engine) logEvent(userID int64, eventType string, level RiskLevel, ruleID int64, detail string, action Action) {
	e.eventsMu.Lock()
	defer e.eventsMu.Unlock()
	e.eventSeq++
	e.events = append(e.events, &Event{
		ID: e.eventSeq, EventType: eventType, UserID: userID,
		Level: level, RuleID: ruleID, Detail: detail,
		Action: action, CreatedAt: time.Now(),
	})
}

// GetEvents 获取风控事件
func (e *Engine) GetEvents(userID int64, limit int) []*Event {
	e.eventsMu.Lock()
	defer e.eventsMu.Unlock()
	var result []*Event
	for i := len(e.events) - 1; i >= 0 && len(result) < limit; i-- {
		if userID <= 0 || e.events[i].UserID == userID {
			result = append(result, e.events[i])
		}
	}
	return result
}
