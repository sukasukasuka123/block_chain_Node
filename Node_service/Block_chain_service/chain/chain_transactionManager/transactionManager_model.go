package chain_transactionManager

// chain/chain_transactionManager/transactionManager_model.go
import (
	"block_chain_Node/Node_service/Block_chain_service/block/transaction"
	"context"

	"github.com/redis/go-redis/v9"
	pool "github.com/sukasukasuka123/TemplatePoolByGO"
)

type TransactionManager struct {
	ChainName        string // 链的名称，用于区分不同链的交易数
	rdbPool          *pool.Pool[*redis.Client]
	ctx              context.Context
	TransChan        chan *transaction.Transaction
	CommittedTxsChan chan []string // 用于接收已提交区块中的交易哈希列表
	cancelChannel    chan struct{}
	TTL              int64 // 交易过期秒数
}

type TransactionWithBlockHash struct {
	Transaction *transaction.Transaction `json:"transaction"` // 交易数据
	BlockHash   string                   `json:"block_hash"`  // 区块哈希
}
