package NeighborNode_Storage

import (
	"block_chain_Node/DataStorage_service/util/database_pool"
	pb "block_chain_Node/proto/Node"
	"database/sql"
	"time"

	_ "github.com/go-sql-driver/mysql"
	pool "github.com/sukasukasuka123/TemplatePoolByGO"
)

type NeighborNodeController struct {
	Pool *pool.Pool[*sql.DB]
	pb.NodeStorageServiceServer
}

func NewMySQLPool() (*pool.Pool[*sql.DB], error) {
	mysqlControl := &database_pool.MySQLControl{}
	mysqlPool, err := pool.NewPool(2, 10, 2, 1, 10*time.Minute, mysqlControl)
	if err != nil {
		return nil, err
	}
	return mysqlPool, nil
}
