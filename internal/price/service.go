// Package price 三价体系模块接口定义。
package price

import (
	"context"

	"github.com/easonspring/web3-exchange/internal/common/types"
)

// PriceService 价格服务接口
type PriceService interface {
	// GetPriceData 获取三价数据
	GetPriceData(ctx context.Context, symbol types.Symbol) (*types.PriceData, error)
	// GetAllPrices 获取所有交易对三价
	GetAllPrices(ctx context.Context) (map[types.Symbol]*types.PriceData, error)
	// SubscribePrice 订阅价格更新
	SubscribePrice(ctx context.Context, symbol types.Symbol) (<-chan *types.PriceData, error)
}

// IndexPriceProvider Index Price 提供者
type IndexPriceProvider interface {
	// GetIndexPrice 获取 Index Price（外部预言机加权）
	GetIndexPrice(ctx context.Context, symbol types.Symbol) (string, error)
	// StartIndexFeed 启动 Index 数据源订阅
	StartIndexFeed(ctx context.Context) error
}

// MarkPriceCalculator Mark Price 计算器
type MarkPriceCalculator interface {
	// Calculate 计算 Mark Price（基于 Index + 资金费率）
	Calculate(ctx context.Context, symbol types.Symbol) (string, error)
	// GetFundingRate 获取当前资金费率
	GetFundingRate(ctx context.Context, symbol types.Symbol) (string, error)
}

// LastPriceTracker Last Price 追踪器
type LastPriceTracker interface {
	// RecordTrade 记录成交价
	RecordTrade(ctx context.Context, trade *types.Trade) error
	// GetLastPrice 获取最新成交价
	GetLastPrice(ctx context.Context, symbol types.Symbol) (string, error)
	// GetPriceHistory 获取历史价格
	GetPriceHistory(ctx context.Context, symbol types.Symbol, limit int) ([]*PriceTick, error)
}

// PriceTick 历史价格点
type PriceTick struct {
	Symbol    types.Symbol `json:"symbol"`
	Price     string       `json:"price"`
	Timestamp int64        `json:"timestamp"`
	Volume    string       `json:"volume"`
}

// OracleAdapter 预言机适配器接口
type OracleAdapter interface {
	// FetchPrice 从预言机获取价格
	FetchPrice(ctx context.Context, symbol types.Symbol) (string, error)
	// ProviderName 预言机名称
	ProviderName() string
	// Healthy 健康检查
	Healthy(ctx context.Context) bool
}
