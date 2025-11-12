package BlockHeader_Storage

import (
	pb "block_chain_Node/proto/BlockHeader"
	"context"
	"database/sql"
	"errors"
	"log"
)

// SaveHeader — 用 MySQL 存储区块头，事务隔离级别为 ReadCommitted
func (hs *HeaderStorageController) SaveHeader(header *pb.HeaderInProto) (*pb.StorageResponseInProto, error) {
	if header == nil {
		return &pb.StorageResponseInProto{
			Success: false,
			Message: "header is nil",
		}, errors.New("header is nil")
	}

	ctx := context.Background()

	// 从连接池获取 MySQL 连接
	res, err := hs.Pool.GetResource(ctx, ctx)
	if err != nil {
		return &pb.StorageResponseInProto{
			Success: false,
			Message: "failed to get db connection: " + err.Error(),
		}, err
	}
	defer hs.Pool.PutResource(ctx, res)
	conn := res.Conn // *sql.DB

	// 开启事务，隔离级别为 ReadCommitted
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return &pb.StorageResponseInProto{
			Success: false,
			Message: "failed to begin transaction: " + err.Error(),
		}, err
	}
	// 确保函数退出时回滚（除非显式提交成功）
	defer func() {
		_ = tx.Rollback()
	}()

	// 插入区块头数据
	query := `
		INSERT INTO block_headers (prev_hash, version, hash, timestamp, nonce, merkle, chain_name)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE 
			prev_hash=VALUES(prev_hash),
			version=VALUES(version),
			timestamp=VALUES(timestamp),
			nonce=VALUES(nonce),
			merkle=VALUES(merkle),
			chain_name=VALUES(chain_name)
	`
	_, err = tx.ExecContext(ctx, query,
		header.PrevHash,
		header.Version,
		header.Hash,
		header.Timestamp,
		header.Nonce,
		header.Merkle,
		hs.ChainName,
	)
	if err != nil {
		log.Printf("SaveHeader insert failed: %v", err)
		return &pb.StorageResponseInProto{
			Success: false,
			Message: "insert failed: " + err.Error(),
		}, err
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		return &pb.StorageResponseInProto{
			Success: false,
			Message: "transaction commit failed: " + err.Error(),
		}, err
	}

	return &pb.StorageResponseInProto{
		Success: true,
		Message: "header stored successfully (ReadCommitted)",
	}, nil
}
