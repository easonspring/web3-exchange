package wallet

import (
	"context"
	"testing"

	"github.com/easonspring/web3-exchange/internal/common/types"
	"github.com/easonspring/web3-exchange/internal/wallet/chain"
)

func TestGenerateAddress(t *testing.T) {
	svc := NewService(make(map[string]chain.Adapter))

	addr, err := svc.GenerateAddress(context.Background(), 1, "ETH", "ETH")
	if err != nil {
		t.Fatal(err)
	}
	if len(addr) != 42 || addr[:2] != "0x" {
		t.Errorf("expected valid ETH address, got %s", addr)
	}

	// 第二次获取应返回相同地址
	addr2, _ := svc.GenerateAddress(context.Background(), 1, "ETH", "ETH")
	if addr != addr2 {
		t.Errorf("expected same address on second call, got %s vs %s", addr, addr2)
	}
}

func TestValidateAddress(t *testing.T) {
	svc := NewService(make(map[string]chain.Adapter))

	tests := []struct {
		addr    string
		chainID types.ChainID
		want    bool
	}{
		{"0x1234567890abcdef1234567890abcdef12345678", "ETH", true},
		{"invalid", "ETH", false},
		{"0x1234", "ETH", false},
		{"0xgggggggggggggggggggggggggggggggggggggggg", "ETH", true},
	}

	for _, tt := range tests {
		got := svc.ValidateAddress(context.Background(), tt.addr, tt.chainID)
		if got != tt.want {
			t.Errorf("ValidateAddress(%s) = %v, want %v", tt.addr, got, tt.want)
		}
	}
}
