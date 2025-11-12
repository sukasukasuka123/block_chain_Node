package Node_service

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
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

// SendNodeRegister 向目标节点发送注册请求
func (n *Node) SendNodeRegister(ctx context.Context, addr string, port int, targetHash string, registerRole Role, privKey ed25519.PrivateKey) error {
	registerPayload := RegisterInfo{
		Port: port,
		Role: registerRole,
	}

	msg := Message{
		From:    n.NodeHash,
		To:      targetHash,
		Type:    "NodeRegister",
		Payload: registerPayload,
	}

	raw, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %w", err)
	}

	// 签名
	signature, err := SignMessage(privKey, raw)
	if err != nil {
		return fmt.Errorf("签名失败: %w", err)
	}

	// 封装发送包（带签名）
	packet := struct {
		Message   json.RawMessage `json:"message"`
		Signature []byte          `json:"signature"`
		PublicKey string          `json:"publicKey"`
	}{
		Message:   raw,
		Signature: signature,
		PublicKey: n.PublicKey,
	}

	packetBytes, err := json.Marshal(packet)
	if err != nil {
		return fmt.Errorf("打包发送数据失败: %w", err)
	}

	// 加密（可选）
	encrypted, err := EncryptMessage(packetBytes)
	if err != nil {
		return fmt.Errorf("加密失败: %w", err)
	}

	// 设置 HTTP 请求
	url := fmt.Sprintf("%s:%d/register", addr, port)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(encrypted))
	if err != nil {
		return fmt.Errorf("创建 HTTP 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 超时与重试逻辑
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("发送注册请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("注册请求被拒绝: %s", string(body))
	}

	n.Logger.Printf("✅ 节点注册成功，目标节点: %s:%d", addr, port)
	return nil
}

// SendMessage 向目标节点发送任意类型的消息（区块、交易、广播等）
func (n *Node) SendMessage(ctx context.Context, targetAddr string, targetPort int, targetHash string, msgType string, payload interface{}, privKey ed25519.PrivateKey) error {
	msg := Message{
		From:    n.NodeHash,
		To:      targetHash,
		Type:    msgType,
		Payload: payload,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %w", err)
	}

	signature, err := SignMessage(privKey, data)
	if err != nil {
		return fmt.Errorf("签名消息失败: %w", err)
	}

	packet := struct {
		Message   json.RawMessage `json:"message"`
		Signature []byte          `json:"signature"`
		PublicKey string          `json:"publicKey"`
	}{
		Message:   data,
		Signature: signature,
		PublicKey: n.PublicKey,
	}

	packetBytes, err := json.Marshal(packet)
	if err != nil {
		return fmt.Errorf("打包发送数据失败: %w", err)
	}

	encrypted, err := EncryptMessage(packetBytes)
	if err != nil {
		return fmt.Errorf("加密消息失败: %w", err)
	}

	url := fmt.Sprintf("%s:%d/message", targetAddr, targetPort)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(encrypted))
	if err != nil {
		return fmt.Errorf("创建 HTTP 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("发送消息失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return errors.New(string(body))
	}

	n.Logger.Printf("📤 消息类型 [%s] 已成功发送至节点 %s:%d", msgType, targetAddr, targetPort)
	return nil
}
