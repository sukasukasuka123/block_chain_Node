package chain_transactionManager

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"block_chain_Node/Node_service/Block_chain_service/block/transaction"
)

// -------------------- receiveTransactions --------------------
func (tm *TransactionManager) receiveTransactions(ctx context.Context) {
	poolName := "mempool_" + tm.ChainName

	for {
		select {
		case <-tm.cancelChannel:
			return
		case tx := <-tm.TransChan:
			res, err := tm.rdbPool.GetResource(ctx, ctx)
			if err != nil {
				fmt.Println("获取 Redis 连接失败:", err)
				continue
			}
			rdb := res.Conn

			data, _ := json.Marshal(tx)
			rdb.HSet(ctx, fmt.Sprintf("%s:index", poolName), tx.TxHash, tx.Timestamp)
			rdb.HSet(ctx, fmt.Sprintf("%s:data", poolName), tx.TxHash, data)

			tm.rdbPool.PutResource(ctx, res)
		}
	}
}

// -------------------- cleanExpiredTransactions --------------------
func (tm *TransactionManager) cleanExpiredTransactions(ctx context.Context, interval time.Duration) {
	poolName := "mempool:" + tm.ChainName
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-tm.cancelChannel:
			return
		case <-ticker.C:
			res, err := tm.rdbPool.GetResource(ctx, ctx)
			if err != nil {
				fmt.Println("[Clean] 获取 Redis 连接失败:", err)
				continue
			}
			rdb := res.Conn

			var expiredHashes []string
			now := time.Now().Unix()
			txMap, _ := rdb.HGetAll(ctx, fmt.Sprintf("%s:index", poolName)).Result()

			for txHash, tsStr := range txMap {
				ts, _ := strconv.ParseInt(tsStr, 10, 64)
				if now-ts > tm.TTL {
					// 检查是否在 inblock 哈希表中存在
					blockHash, _ := rdb.HGet(ctx, fmt.Sprintf("%s:inblock", poolName), txHash).Result()
					if blockHash == "" { // 未在区块中
						expiredHashes = append(expiredHashes, txHash)
					}
				}
			}

			if len(expiredHashes) > 0 {
				rdb.HDel(ctx, fmt.Sprintf("%s:index", poolName), expiredHashes...)
				rdb.HDel(ctx, fmt.Sprintf("%s:data", poolName), expiredHashes...)
				fmt.Printf("[Clean] 清理了 %d 条过期且未打包的交易\n", len(expiredHashes))
			}

			tm.rdbPool.PutResource(ctx, res)
		}
	}
}

// -------------------- archiveCommittedTransactions --------------------
func (tm *TransactionManager) archiveCommittedTransactions(ctx context.Context) {
	poolName := "mempool:" + tm.ChainName

	for {
		select {
		case <-tm.cancelChannel:
			return
		case txHashes := <-tm.CommittedTxsChan:
			if len(txHashes) == 0 {
				continue
			}

			// Step 1: 获取交易数据
			txsToArchive, err := tm.getTxsFromMempool(ctx, txHashes, poolName)
			if err != nil {
				fmt.Println("[Archive] 获取 Redis 交易数据失败:", err)
				continue
			}

			// Step 2: 获取对应的 BlockHash（从 inblock 哈希表中读取）
			blockMap, err := tm.getBlockHashesForTxs(ctx, txHashes, poolName)
			if err != nil {
				fmt.Println("[Archive] 获取 inblock 区块哈希失败:", err)
				continue
			}

			// Step 3: 将交易封装成 TransactionWithBlockHash
			var wrappedDocs []interface{}
			for _, doc := range txsToArchive {
				if txMap, ok := doc.(map[string]interface{}); ok {
					txHash, _ := txMap["tx_hash"].(string)
					blockHash := blockMap[txHash]

					wrapped := TransactionWithBlockHash{
						Transaction: convertToTransactionStruct(txMap),
						BlockHash:   blockHash,
					}
					wrappedDocs = append(wrappedDocs, wrapped)
				}
			}

			// Step 4: 插入 MongoDB（等数据存储微服务的实现）
			// if err := tm.insertTxsToMongo(ctx, wrappedDocs); err != nil {
			// 	fmt.Println("[Archive] MongoDB 归档失败:", err)
			// 	continue
			// }

			// Step 5: 清理 Redis Mempool
			tm.cleanupMempool(ctx, txHashes, poolName)
			fmt.Printf("[Archive] 成功归档并清理了 %d 条交易\n", len(txHashes))
		}
	}
}

// -------------------- 辅助函数：从 Redis 批量获取完整交易数据 --------------------
func (tm *TransactionManager) getTxsFromMempool(ctx context.Context, txHashes []string, poolName string) ([]interface{}, error) {
	res, err := tm.rdbPool.GetResource(ctx, ctx)
	if err != nil {
		return nil, err
	}
	defer tm.rdbPool.PutResource(ctx, res)
	rdb := res.Conn

	dataKey := fmt.Sprintf("%s:data", poolName)
	results, err := rdb.HMGet(ctx, dataKey, txHashes...).Result()
	if err != nil {
		return nil, err
	}

	var documents []interface{}
	for _, result := range results {
		if txDataStr, ok := result.(string); ok && txDataStr != "" {
			var doc map[string]interface{}
			if err := json.Unmarshal([]byte(txDataStr), &doc); err == nil {
				documents = append(documents, doc)
			}
		}
	}
	return documents, nil
}

// -------------------- 辅助函数：获取每个交易对应的 BlockHash --------------------
func (tm *TransactionManager) getBlockHashesForTxs(ctx context.Context, txHashes []string, poolName string) (map[string]string, error) {
	res, err := tm.rdbPool.GetResource(ctx, ctx)
	if err != nil {
		return nil, err
	}
	defer tm.rdbPool.PutResource(ctx, res)
	rdb := res.Conn

	inBlockKey := fmt.Sprintf("%s:inblock", poolName)
	results, err := rdb.HMGet(ctx, inBlockKey, txHashes...).Result()
	if err != nil {
		return nil, err
	}

	blockMap := make(map[string]string)
	for i, v := range results {
		if blockHash, ok := v.(string); ok && blockHash != "" {
			blockMap[txHashes[i]] = blockHash
		}
	}
	return blockMap, nil
}

// -------------------- 辅助函数：将 map[string]interface{} 转为 *transaction.Transaction --------------------
func convertToTransactionStruct(txMap map[string]interface{}) *transaction.Transaction {
	data, _ := json.Marshal(txMap)
	var tx transaction.Transaction
	_ = json.Unmarshal(data, &tx)
	return &tx
}

// -------------------- 批量插入 MongoDB(在数据存储微服务实现) --------------------
// func (tm *TransactionManager) insertTxsToMongo(ctx context.Context, documents []interface{}) error {
// 	res, err := tm.mongoPool.GetResource(ctx, ctx)
// 	if err != nil {
// 		return err
// 	}
// 	defer tm.mongoPool.PutResource(ctx, res)
// 	client := res.Conn

// 	collection := client.Database("blockchain_db").Collection(tm.ChainName)
// 	_, err = collection.InsertMany(ctx, documents)
// 	if mongo.IsDuplicateKeyError(err) {
// 		fmt.Println("[MongoDB] 忽略重复插入错误:", err)
// 		return nil
// 	}
// 	return err
// }

// -------------------- 清理 Mempool --------------------
func (tm *TransactionManager) cleanupMempool(ctx context.Context, txHashes []string, poolName string) {
	res, err := tm.rdbPool.GetResource(ctx, ctx)
	if err != nil {
		fmt.Println("[Cleanup] 获取 Redis 连接失败:", err)
		return
	}
	defer tm.rdbPool.PutResource(ctx, res)
	rdb := res.Conn

	indexKey := fmt.Sprintf("%s:index", poolName)
	dataKey := fmt.Sprintf("%s:data", poolName)
	inBlockKey := fmt.Sprintf("%s:inblock", poolName)

	pipe := rdb.Pipeline()
	pipe.HDel(ctx, indexKey, txHashes...)
	pipe.HDel(ctx, dataKey, txHashes...)
	pipe.HDel(ctx, inBlockKey, txHashes...) // 删除交易对应的 blockHash 映射
	_, err = pipe.Exec(ctx)
	if err != nil {
		fmt.Println("[Cleanup] Redis 批量清理失败:", err)
	}
}

// -------------------- Heartbeat --------------------
func (tm *TransactionManager) Heartbeat(interval time.Duration) {
	go tm.receiveTransactions(tm.ctx)
	go tm.cleanExpiredTransactions(tm.ctx, interval)
	go tm.archiveCommittedTransactions(tm.ctx)
}

func (tm *TransactionManager) Stop() {
	close(tm.cancelChannel)
}
