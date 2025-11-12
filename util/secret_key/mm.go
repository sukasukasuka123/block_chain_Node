package util

import (
	"crypto/ed25519"
	"crypto/sha256"
)

// SignMessage 用节点的私钥签名消息（可扩展为 ECDSA 或 BLS）
func SignMessage(privateKey ed25519.PrivateKey, data []byte) ([]byte, error) {
	hash := sha256.Sum256(data)
	return ed25519.Sign(privateKey, hash[:]), nil
}

// VerifyMessage 验证签名合法性
func VerifyMessage(pubKey string, data, sig []byte) bool {
	hash := sha256.Sum256(data)
	pub := []byte(pubKey) // 这里暂时假设公钥是字节字符串，可根据实际情况解码
	return ed25519.Verify(pub, hash[:], sig)
}

// EncryptMessage 模拟加密过程（可替换为实际加密算法，如 AES-GCM）
func EncryptMessage(data []byte) ([]byte, error) {
	// 在正式环境中使用对称密钥 + 非对称密钥协商机制
	return data, nil
}
