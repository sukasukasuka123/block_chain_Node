package header

// block/header/NewHeader.go
import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// NewHash 根据区块头核心数据生成哈希
func NewHash(prevHash, merkle string, timestamp time.Time, nonce int) string {
	data := fmt.Sprintf("%s:%s:%d:%d", prevHash, merkle, timestamp.UnixNano(), nonce)
	hashBytes := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hashBytes[:])
}

// NewNonce 生成一个随机 nonce
func NewNonce() int {
	rand.Seed(time.Now().UnixNano())
	return rand.Intn(1_000_000_000) // 生成一个较大的随机数
}

// NewHeader 创建一个新的区块头
func NewHeader(prevHash string, merkle string) *Header {
	nonce := NewNonce()
	timestamp := time.Now()
	hash := NewHash(prevHash, merkle, timestamp, nonce)

	return &Header{
		PrevHash:  prevHash,
		Hash:      hash,
		Merkle:    merkle,
		Timestamp: timestamp,
		Nonce:     nonce,
	}
}

func MineBlock(prevHash, merkle string, difficulty int) *Header {
	var nonce int
	var hash string
	target := strings.Repeat("0", difficulty)

	for {
		nonce = NewNonce()
		hash = NewHash(prevHash, merkle, time.Now(), nonce)
		if strings.HasPrefix(hash, target) {
			break
		}
	}

	return &Header{
		PrevHash:  prevHash,
		Hash:      hash,
		Merkle:    merkle,
		Nonce:     nonce,
		Timestamp: time.Now(),
	}
}
