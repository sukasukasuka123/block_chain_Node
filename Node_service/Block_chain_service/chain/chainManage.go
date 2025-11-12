package chain

// chain/chainManage.go
import (
	"block_chain_Node/Node_service/Block_chain_service/block"
	"block_chain_Node/Node_service/Block_chain_service/block/transaction"
	transactionManager "block_chain_Node/Node_service/Block_chain_service/chain/chain_transactionManager"
	"encoding/json"
)

// 创建新链，共享同一个 Redis 池
func (cm *ChainManager) NewChain(name string) (*Chain, error) {
	tm, err := transactionManager.NewTransactionManager(name, cm.ctx, 100)
	if err != nil {
		return nil, err
	}
	return &Chain{
		name:               name,
		rdbPool:            cm.rdbPool,
		ctx:                cm.ctx,
		cancelCh:           make(chan struct{}),
		TransactionManager: tm,
	}, nil
}

// 根据链名称获取链的信息
// 获取链长度
func (cm *ChainManager) GetChainLength(name string) (int, error) {
	// 这里可以根据名称从数据库或其他存储中获取链的信息
	res, err := cm.rdbPool.GetResource(cm.ctx, cm.ctx)
	if err != nil {
		return 0, err
	}
	defer cm.rdbPool.PutResource(cm.ctx, res)
	rdb := res.Conn
	// 根据名字获取list长度
	length, err := rdb.LLen(cm.ctx, name).Result()
	return int(length), err
}

// 获取链的最新区块
func (cm *ChainManager) GetLatestBlock(name string) (*block.Block, error) {
	// 这里可以根据名称从数据库或其他存储中获取链的最新区块
	res, err := cm.rdbPool.GetResource(cm.ctx, cm.ctx)
	if err != nil {
		return nil, err
	}
	defer cm.rdbPool.PutResource(cm.ctx, res)
	rdb := res.Conn
	// 获取list的最后一个元素
	jsonBlock, err := rdb.LIndex(cm.ctx, name, -1).Result()
	if err != nil {
		return nil, err
	}
	var block block.Block
	err = json.Unmarshal([]byte(jsonBlock), &block)
	return &block, err
}

// 选择链加入交易
func (cm *ChainManager) AddTransactionToChainPool(tx *transaction.Transaction) error {
	// 这里可以根据交易的内容选择链
	name := tx.ChainName
	// 根据名称构造一个暂时的chain结构体，用于调用AddTransaction方法
	chain, err := cm.NewChain(name)
	if err != nil {
		return err
	}
	chain.TransactionManager.AddTransaction(tx)
	return nil
}
