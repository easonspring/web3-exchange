// Package zk ZK 验证接口（预留）。
//
// ZK 证明用于 ModeB 的无信任验证：
//   证明内容：撮合引擎正确执行了订单簿匹配
//   验证方：链上合约
package zk

// Proof ZK 证明
type Proof struct {
	CircuitID   string `json:"circuit_id"`
	Proof       []byte `json:"proof"`
	PublicInput []byte `json:"public_input"`
	Witness     []byte `json:"-"`
}

// Verifier ZK 证明验证器接口
type Verifier interface {
	// GenerateMatchingProof 生成撮合证明
	// orderBook: 订单簿快照
	// orders: 订单列表
	// trades: 成交结果
	GenerateMatchingProof(orderBook []byte, orders []byte, trades []byte) (*Proof, error)

	// VerifyMatchingProof 验证撮合证明
	VerifyMatchingProof(proof *Proof) (bool, error)
}

// StubVerifier 存根实现，生产环境替换为真实 ZK 电路
type StubVerifier struct{}

func NewStubVerifier() *StubVerifier {
	return &StubVerifier{}
}

func (v *StubVerifier) GenerateMatchingProof(orderBook []byte, orders []byte, trades []byte) (*Proof, error) {
	return &Proof{
		CircuitID:   "matching_stub_v1",
		Proof:       []byte("stub_proof"),
		PublicInput: append(orderBook, orders...),
	}, nil
}

func (v *StubVerifier) VerifyMatchingProof(proof *Proof) (bool, error) {
	return true, nil
}
