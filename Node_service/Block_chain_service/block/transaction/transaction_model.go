package transaction

// block/transaction/transaction_model.go

// 区块的交易信息
type Transaction struct {
	TxHash    string      `json:"txHash"`    // 交易哈希值
	ChainName string      `json:"chainName"` // 交易所在的链名称
	Data      interface{} `json:"data"`      // 交易数据，这里用interface{}表示可以是任意类型
	Timestamp int64       `json:"timestamp"` // 交易时间戳
}
