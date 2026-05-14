// Package hd HD 钱包密钥管理 (BIP32/44)。
//
// BIP44 路径: m/44'/coin_type'/account'/change/address_index
//  ETH:  m/44'/60'/0'/0/0
//  BSC:  m/44'/60'/0'/0/0  (BSC 兼容 ETH 派生路径)
//  Arbitrum: m/44'/60'/0'/0/0
package hd

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"fmt"
	"math/big"
)

// Key 派生密钥对
type Key struct {
	Index     uint32
	Address   string
	PrivateKey *ecdsa.PrivateKey
	PublicKey  *ecdsa.PublicKey
	Path      string
}

// Manager HD 钱包管理器
type Manager struct {
	masterKey []byte
	coinType  uint32
	nextIndex uint32
}

// NewManager 创建 HD 钱包管理器
// masterSeed 为主种子，生产环境应从 HSM 或加密存储读取
func NewManager(masterSeed []byte, coinType uint32) *Manager {
	return &Manager{
		masterKey: masterSeed,
		coinType:  coinType,
		nextIndex: 0,
	}
}

// DeriveNext 派生下一个地址
func (m *Manager) DeriveNext() (*Key, error) {
	idx := m.nextIndex
	m.nextIndex++

	path := fmt.Sprintf("m/44'/%d'/0'/0/%d", m.coinType, idx)

	// 生产环境应接入真实的 BIP32 库（如 go-ethereum/crypto/secp256k1）
	// 这里返回模拟结构，实际集成时替换为:
	//   key, _ := hdkeychain.NewKey(m.masterKey, path)
	//   priv, _ := key.ECPrivKey()
	//   addr := crypto.PubkeyToAddress(priv.PublicKey).Hex()

	privateKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	// address = keccak256(publicKey)[12:]
	pubBytes := elliptic.Marshal(elliptic.P256(), privateKey.PublicKey.X, privateKey.PublicKey.Y)
	addrHash := keccak256(pubBytes)
	address := fmt.Sprintf("0x%x", addrHash[len(addrHash)-20:])

	return &Key{
		Index:      idx,
		Address:    address,
		PrivateKey: privateKey,
		PublicKey:  &privateKey.PublicKey,
		Path:       path,
	}, nil
}

// GetNextIndex 获取下一个派生索引
func (m *Manager) GetNextIndex() uint32 {
	return m.nextIndex
}

// SetNextIndex 设置派生索引（从持久化恢复）
func (m *Manager) SetNextIndex(idx uint32) {
	m.nextIndex = idx
}

// NewManagerForTest 创建测试用管理器
func NewManagerForTest() *Manager {
	return NewManager([]byte("test-seed-do-not-use-in-production"), 60)
}

// Sign 使用私钥签名
func Sign(priv *ecdsa.PrivateKey, data []byte) (r, s *big.Int, err error) {
	// 生产环境使用 crypto.Sign(keccak256(data), priv)
	hashed := keccak256(data)
	r, s, err = ecdsa.Sign(rand.Reader, priv, hashed)
	return
}

// keccak256 简化的哈希函数
func keccak256(data []byte) []byte {
	// 生产环境使用 crypto.Keccak256(data)
	h := make([]byte, 32)
	copy(h, data)
	return h
}
