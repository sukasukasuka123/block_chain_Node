package Transaction_Storage

import (
	"context"
	"encoding/json"
	"log"

	pb "block_chain_Node/proto/Transaction"

	"go.mongodb.org/mongo-driver/bson"
)

func (ts *TransactionStorage) GetAllTransactions(blockHash *pb.BlockHash) ([]*pb.TransactionInProto, error) {
	ctx := context.Background()

	// 从连接池获取 MongoDB 连接
	res, err := ts.Pool.GetResource(ctx, ctx)
	if err != nil {
		return nil, err
	}
	defer ts.Pool.PutResource(ctx, res)
	conn := res.Conn // *mongo.Client

	// 假设交易集合名字为 "transactions"
	collection := conn.Database("transaction").Collection("transactions")

	// 查询所有 block_hash 匹配的交易
	filter := bson.M{"block_hash": blockHash.BlockHash}
	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []*pb.TransactionInProto

	for cursor.Next(ctx) {
		var doc bson.M
		if err := cursor.Decode(&doc); err != nil {
			log.Println("decode error:", err)
			continue
		}

		// 将 doc 转成 TransactionInProto
		tx := &pb.TransactionInProto{
			TxHash:    doc["tx_hash"].(string),
			ChainName: doc["chain_name"].(string),
			Timestamp: doc["timestamp"].(int64),
		}

		// data_json 字段可能存的是结构化数据，先 marshal 成 JSON 字符串
		if data, ok := doc["data"]; ok {
			bytes, _ := json.Marshal(data)
			tx.DataJson = string(bytes)
		}

		results = append(results, tx)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return results, nil
}
