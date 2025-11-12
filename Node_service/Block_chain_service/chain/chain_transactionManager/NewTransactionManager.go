package chain_transactionManager

// chain/chain_transactionManager/NewTransactionManager.go
import (
	"block_chain_Node/Node_service/Block_chain_service/block/transaction"
	DBControl "block_chain_Node/util/database_pool"
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	pool "github.com/sukasukasuka123/TemplatePoolByGO"
)

func NewTransactionManager(name string, ctx context.Context, ttl int64) (*TransactionManager, error) {
	rcontrol := &DBControl.RedisControl{}

	rp, err := pool.NewPool[*redis.Client](
		2,             // 最小池大小
		10,            // 最大池大小
		2,             // 扩容步长
		1,             // 缩容步长
		5*time.Minute, // 资源存活时间
		rcontrol,
	)
	if err != nil {
		return nil, err
	}

	if err != nil {
		return nil, err
	}
	return &TransactionManager{
		ChainName:     name,
		TransChan:     make(chan *transaction.Transaction, 100),
		rdbPool:       rp,
		ctx:           ctx,
		cancelChannel: make(chan struct{}),
		TTL:           ttl,
	}, nil
}
