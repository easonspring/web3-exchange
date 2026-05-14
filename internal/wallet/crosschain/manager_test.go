package crosschain

import (
	"context"
	"math/big"
	"testing"

	"github.com/easonspring/web3-exchange/internal/common/types"
	"github.com/easonspring/web3-exchange/internal/wallet/chain"
)

type mockAdapter struct {
	chainID string
}

func (m *mockAdapter) ChainID() types.ChainID    { return types.ChainID(m.chainID) }
func (m *mockAdapter) GetBalance(ctx context.Context, address, currency string) (*big.Int, error) {
	return big.NewInt(1000000000000000000), nil // 1 ETH
}
func (m *mockAdapter) SendTx(ctx context.Context, rawTx interface{}) (string, error) { return "0xtx", nil }
func (m *mockAdapter) GetTxStatus(ctx context.Context, txHash string) (*chain.TxStatus, error) {
	return &chain.TxStatus{Success: true, Confirmations: 12}, nil
}
func (m *mockAdapter) EstimateGas(ctx context.Context, from, to, data string) (*big.Int, error) {
	return big.NewInt(21000), nil
}
func (m *mockAdapter) GetBlockNumber(ctx context.Context) (uint64, error) { return 100, nil }
func (m *mockAdapter) GetBlockByNumber(ctx context.Context, number uint64) (*chain.BlockHead, error) {
	return &chain.BlockHead{Number: number}, nil
}
func (m *mockAdapter) GetLogs(ctx context.Context, fromBlock, toBlock uint64, contract string) ([]*chain.TransferLog, error) {
	return nil, nil
}
func (m *mockAdapter) SubscribeNewBlock(ctx context.Context) (<-chan *chain.BlockHead, error) {
	return make(chan *chain.BlockHead), nil
}

func TestUnifiedBalance(t *testing.T) {
	adapters := map[string]chain.Adapter{
		"ETH": &mockAdapter{chainID: "ETH"},
		"BSC": &mockAdapter{chainID: "BSC"},
	}
	mgr := NewAssetManager(adapters, "0xhotwallet")

	// 刷新两个链的余额
	mgr.RefreshBalance(context.Background(), "ETH", "ETH")
	mgr.RefreshBalance(context.Background(), "BSC", "ETH")

	balances := mgr.GetUnifiedBalance(context.Background(), "ETH")
	if len(balances) != 2 {
		t.Errorf("expected 2 chain balances, got %d", len(balances))
	}
}

func TestSupportedChains(t *testing.T) {
	adapters := map[string]chain.Adapter{
		"ETH": &mockAdapter{chainID: "ETH"},
		"BSC": &mockAdapter{chainID: "BSC"},
	}
	mgr := NewAssetManager(adapters, "0xhotwallet")
	chains := mgr.GetSupportedChains()
	if len(chains) != 2 {
		t.Errorf("expected 2 chains, got %d", len(chains))
	}
}
