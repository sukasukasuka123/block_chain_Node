package header

//  block/header/header_model.go
import "time"

// 区块链的头部信息
type Header struct {
	PrevHash  string    `json:"praveHash"` // 前一个区块的哈希值
	Version   int       `json:"version"`   // 版本号
	Hash      string    `json:"hash"`      // 当前区块的哈希值
	Timestamp time.Time `json:"timestamp"` // 时间戳
	Nonce     int       `json:"nonce"`     // 随机数
	Merkle    string    `json:"merkle"`    // 默克尔树的根哈希值
}
