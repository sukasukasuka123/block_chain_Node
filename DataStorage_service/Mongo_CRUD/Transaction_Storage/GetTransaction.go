package Transaction_Storage

import (
	pb "block_chain_Node/proto/Transaction"
	"context"
	"encoding/json"
	"log"

	"go.mongodb.org/mongo-driver/bson"
)

func (ts *TransactionStorage) GetTransactions(tx_hash *pb.TransactionHash) (*pb.TransactionInProto, error) {
	ctx := context.Background()

	// 从连接池获取 MongoDB 连接
	res, err := ts.Pool.GetResource(ctx, ctx)
	if err != nil {
		return nil, err
	}
	defer ts.Pool.PutResource(ctx, res)
	conn := res.Conn // *mongo.Client

	filter := bson.M{"tx_hash": tx_hash.TxHash}
	cursor, err := conn.Database("transaction").Collection("transactions").Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result *pb.TransactionInProto
	for cursor.Next(ctx) {
		var doc bson.M
		if err := cursor.Decode(&doc); err != nil {
			log.Println("decode error:", err)
			continue
		}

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
		result = tx
		break // 只取第一个结果
	}
	return result, nil
}
