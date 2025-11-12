package chain

// chain/chain_model.go
import (
	"context"
	"time"

	transactionManager "block_chain_Node/Node_service/Block_chain_service/chain/chain_transactionManager"
	DBControl "block_chain_Node/util/database_pool"

	"github.com/redis/go-redis/v9"
	pool "github.com/sukasukasuka123/TemplatePoolByGO"
)

// -------------------------
//  核心结构
// -------------------------

type ChainManager struct {
	rdbPool    *pool.Pool[*redis.Client]
	ctx        context.Context
	cancelChan chan struct{}
}

type Chain struct {
	name               string
	rdbPool            *pool.Pool[*redis.Client]
	ctx                context.Context
	cancelCh           chan struct{}
	TransactionManager *transactionManager.TransactionManager
}

// 初始化 ChainManager
func NewChainManager(ctx context.Context) (*ChainManager, error) {
	control := &DBControl.RedisControl{}

	p, err := pool.NewPool[*redis.Client](
		2,             // 最小池大小
		10,            // 最大池大小
		2,             // 扩容步长
		1,             // 缩容步长
		5*time.Minute, // 资源存活时间
		control,
	)
	if err != nil {
		return nil, err
	}

	return &ChainManager{
		rdbPool:    p,
		ctx:        ctx,
		cancelChan: make(chan struct{}),
	}, nil
}

func (c *Chain) listKey() string {
	return "chain:" + c.name + ":blocks"
}

func (c *Chain) hashKey() string {
	return "chain:" + c.name + ":hash"
}
