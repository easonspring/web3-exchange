// Package market 市场数据模块接口定义。
package market

import (
	"context"

	"github.com/easonspring/web3-exchange/internal/common/types"
)

// MarketDataService 市场数据服务
type MarketDataService interface {
	// GetTicker 获取 Ticker
	GetTicker(ctx context.Context, symbol types.Symbol) (*Ticker, error)
	// GetAllTickers 获取所有 Ticker
	GetAllTickers(ctx context.Context) ([]*Ticker, error)
	// GetKlines 获取 K 线
	GetKlines(ctx context.Context, symbol types.Symbol, interval string, limit int) ([]*Kline, error)
	// GetDepth 获取深度数据
	GetDepth(ctx context.Context, symbol types.Symbol, limit int) (*Depth, error)
}

// Ticker 行情数据
type Ticker struct {
	Symbol      types.Symbol `json:"symbol"`
	Open        string       `json:"open"`
	High        string       `json:"high"`
	Low         string       `json:"low"`
	Close       string       `json:"close"`
	Volume      string       `json:"volume"`
	Turnover    string       `json:"turnover"`
	Change      string       `json:"change"`
	ChangeRate  string       `json:"change_rate"`
	Timestamp   int64        `json:"timestamp"`
}

// Kline K 线数据
type Kline struct {
	Symbol     types.Symbol `json:"symbol"`
	Interval   string       `json:"interval"`
	Open       string       `json:"open"`
	High       string       `json:"high"`
	Low        string       `json:"low"`
	Close      string       `json:"close"`
	Volume     string       `json:"volume"`
	Turnover   string       `json:"turnover"`
	OpenTime   int64        `json:"open_time"`
	CloseTime  int64        `json:"close_time"`
}

// Depth 市场深度
type Depth struct {
	Symbol    types.Symbol `json:"symbol"`
	Bids      [][2]string  `json:"bids"`
	Asks      [][2]string  `json:"asks"`
	Timestamp int64        `json:"timestamp"`
}
