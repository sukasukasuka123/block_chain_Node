package BlockHeader_Storage

import (
	"block_chain_Node/DataStorage_service/util/database_pool"
	pb "block_chain_Node/proto/BlockHeader"
	"database/sql"
	"time"

	_ "github.com/go-sql-driver/mysql"
	pool "github.com/sukasukasuka123/TemplatePoolByGO"
)

// 区块头存储服务，用 MySQL 存储
type HeaderStorageController struct {
	ChainName string
	Pool      *pool.Pool[*sql.DB]
	pb.UnimplementedHeaderStorageServiceServer
}

// 初始化 MySQL 连接池
func NewMySQLPool() (*pool.Pool[*sql.DB], error) {
	mysqlControl := &database_pool.MySQLControl{}
	mysqlPool, err := pool.NewPool(2, 10, 2, 1, 10*time.Minute, mysqlControl)
	if err != nil {
		return nil, err
	}
	return mysqlPool, nil
}
