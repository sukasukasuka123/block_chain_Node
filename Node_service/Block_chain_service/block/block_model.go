package block

// block/block_model.go
import (
	"block_chain_Node/Node_service/Block_chain_service/block/header"
	"block_chain_Node/Node_service/Block_chain_service/block/transaction"
)

// 这个是区块的结构，主要作用是构造出json格式方便redislist存储这个json以及更新这个json
type Block struct {
	Header       header.Header             `json:"header"`       // 区块头
	Transactions []transaction.Transaction `json:"transactions"` // 区块中的交易列表
}
