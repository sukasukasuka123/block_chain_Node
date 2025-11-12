package Transaction_Storage

import (
	pb "block_chain_Node/proto/Transaction"
	"context"
	"encoding/json"
	"errors"
	"log"

	"go.mongodb.org/mongo-driver/bson"
)

func (ts *TransactionStorage) SaveTransaction(transaction *pb.TransactionInProto) (*pb.StorageResponse, error) {
	if transaction == nil {
		return nil, errors.New("transaction is nil")
	}

	ctx := context.Background()

	// 从连接池获取 MongoDB 连接
	res, err := ts.Pool.GetResource(ctx, ctx)
	if err != nil {
		return nil, err
	}
	defer ts.Pool.PutResource(ctx, res)
	conn := res.Conn // *mongo.Client

	// 尝试解析 DataJson
	var data interface{}
	if transaction.DataJson != "" {
		if err := json.Unmarshal([]byte(transaction.DataJson), &data); err != nil {
			log.Println("warning: failed to unmarshal DataJson, storing as raw string:", err)
			data = transaction.DataJson
		}
	}

	// 构建 BSON 文档
	doc := bson.M{
		"tx_hash":    transaction.TxHash,
		"chain_name": transaction.ChainName,
		"timestamp":  transaction.Timestamp,
		"data":       data,
	}

	collection := conn.Database("transaction").Collection("transactions")

	// 插入文档
	_, err = collection.InsertOne(ctx, doc)
	if err != nil {
		return &pb.StorageResponse{
			Success: false,
			Message: "insert failed: " + err.Error(),
		}, err
	}

	return &pb.StorageResponse{
		Success: true,
		Message: "transaction stored successfully",
	}, nil
}
