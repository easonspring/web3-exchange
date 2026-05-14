// Package chain 区块链适配器接口与基础实现。
package chain

import (
	"context"
	"math/big"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/common/types"
)

// TxStatus 交易状态
type TxStatus struct {
	Hash         string `json:"hash"`
	BlockNumber  uint64 `json:"block_number"`
	Confirmations uint64 `json:"confirmations"`
	Success      bool   `json:"success"`
	BlockHash    string `json:"block_hash,omitempty"`
}

// BlockHead 区块头
type BlockHead struct {
	Number     uint64 `json:"number"`
	Hash       string `json:"hash"`
	ParentHash string `json:"parent_hash"`
	Timestamp  uint64 `json:"timestamp"`
}

// TransferLog 转账日志
type TransferLog struct {
	TxHash    string       `json:"tx_hash"`
	From      string       `json:"from"`
	To        string       `json:"to"`
	Value     *big.Int     `json:"value"`
	Currency  string       `json:"currency"`
	Contract  string       `json:"contract,omitempty"`
	LogIndex  uint         `json:"log_index"`
	BlockHash string       `json:"block_hash"`
	BlockNum  uint64       `json:"block_num"`
	Timestamp uint64       `json:"timestamp"`
}

// Adapter 链适配器接口
type Adapter interface {
	ChainID() types.ChainID
	GetBalance(ctx context.Context, address, currency string) (*big.Int, error)
	SendTx(ctx context.Context, rawTx interface{}) (string, error)
	GetTxStatus(ctx context.Context, txHash string) (*TxStatus, error)
	EstimateGas(ctx context.Context, from, to, data string) (*big.Int, error)
	GetBlockNumber(ctx context.Context) (uint64, error)
	GetBlockByNumber(ctx context.Context, number uint64) (*BlockHead, error)
	GetLogs(ctx context.Context, fromBlock, toBlock uint64, contract string) ([]*TransferLog, error)
	SubscribeNewBlock(ctx context.Context) (<-chan *BlockHead, error)
}

// Config 链配置
type Config struct {
	RPCURL        string
	WSURL         string
	ChainID       *big.Int
	Confirmations uint64
	GasLimit      uint64
	GasPrice      *big.Int
}

// ToDecimals 将链上小数转换为标准单位
func ToDecimals(value *big.Int, decimals int) decimal.Decimal {
	divisor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	d, _ := decimal.NewFromString(value.String())
	dv, _ := decimal.NewFromString(divisor.String())
	return d.Div(dv)
}
