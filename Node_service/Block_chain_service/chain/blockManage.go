package chain

// chain/blockManage.go
import (
	"block_chain_Node/Node_service/Block_chain_service/block"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
)

func (c *Chain) AddBlock(b *block.Block) error {
	res, err := c.rdbPool.GetResource(c.ctx, c.ctx)
	if err != nil {
		return fmt.Errorf("获取 Redis 连接失败: %w", err)
	}
	defer c.rdbPool.PutResource(c.ctx, res)
	rdb := res.Conn

	blockJSON, err := json.Marshal(b)
	if err != nil {
		return fmt.Errorf("序列化区块失败: %w", err)
	}

	listKey := c.listKey()
	hashKey := c.hashKey()

	idx, err := rdb.LLen(c.ctx, listKey).Result()
	if err != nil {
		return fmt.Errorf("获取链长度失败: %w", err)
	}

	// 原子写入
	_, err = rdb.TxPipelined(c.ctx, func(pipe redis.Pipeliner) error {
		pipe.RPush(c.ctx, listKey, blockJSON)
		pipe.HSet(c.ctx, hashKey, b.Header.Hash, idx)
		return nil
	})
	if err != nil {
		return fmt.Errorf("添加区块事务失败: %w", err)
	}

	return nil
}

// 根据 hash 获取区块
func (c *Chain) GetBlock(hash string) (*block.Block, error) {
	res, err := c.rdbPool.GetResource(c.ctx, c.ctx)
	if err != nil {
		return nil, fmt.Errorf("获取 Redis 连接失败: %w", err)
	}
	defer c.rdbPool.PutResource(c.ctx, res)
	rdb := res.Conn

	listKey := c.listKey()
	hashKey := c.hashKey()

	idxStr, err := rdb.HGet(c.ctx, hashKey, hash).Result()
	if err != nil {
		return nil, fmt.Errorf("hash 映射未找到: %w", err)
	}

	idx, err := strconv.ParseInt(idxStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("hash 映射解析失败: %w", err)
	}

	blockJSON, err := rdb.LIndex(c.ctx, listKey, idx).Result()
	if err != nil {
		return nil, fmt.Errorf("读取区块失败: %w", err)
	}

	var blk block.Block
	if err := json.Unmarshal([]byte(blockJSON), &blk); err != nil {
		return nil, fmt.Errorf("区块反序列化失败: %w", err)
	}

	return &blk, nil
}

// 更新区块内容（hash 不变）
func (c *Chain) UpdateBlock(hash string, b *block.Block) error {
	res, err := c.rdbPool.GetResource(c.ctx, c.ctx)
	if err != nil {
		return fmt.Errorf("获取 Redis 连接失败: %w", err)
	}
	defer c.rdbPool.PutResource(c.ctx, res)
	rdb := res.Conn

	listKey := c.listKey()
	hashKey := c.hashKey()

	idxStr, err := rdb.HGet(c.ctx, hashKey, hash).Result()
	if err != nil {
		return fmt.Errorf("hash 映射未找到: %w", err)
	}

	idx, err := strconv.ParseInt(idxStr, 10, 64)
	if err != nil {
		return fmt.Errorf("hash 映射解析失败: %w", err)
	}

	blockJSON, err := json.Marshal(b)
	if err != nil {
		return fmt.Errorf("区块序列化失败: %w", err)
	}

	// 更新 List 中完整内容，hash 不变
	if _, err := rdb.LSet(c.ctx, listKey, idx, blockJSON).Result(); err != nil {
		return fmt.Errorf("区块更新失败: %w", err)
	}

	return nil
}
