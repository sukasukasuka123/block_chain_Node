package Transaction_Storage

import (
	"block_chain_Node/DataStorage_service/util/database_pool"
	pb "block_chain_Node/proto/Transaction"
	"time"

	pool "github.com/sukasukasuka123/TemplatePoolByGO"
	"go.mongodb.org/mongo-driver/mongo"
)

type TransactionStorage struct {
	Pool                                            *pool.Pool[*mongo.Client] // 数据库连接池
	pb.UnimplementedTransactionStorageServiceServer                           // 实现 gRPC 服务接口
}

// 新建/初始化 数据库连接池
func NewMongoDBPool() (*pool.Pool[*mongo.Client], error) {
	MongoControl := &database_pool.MongoControl{}
	MongoPool, err := pool.NewPool(2, 10, 2, 1, 5*time.Minute, MongoControl)
	if err != nil {
		return nil, err
	}
	return MongoPool, nil
}
