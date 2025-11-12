package BlockHeader_Storage

import (
	pb "block_chain_Node/proto/BlockHeader"
	"context"
	"database/sql"
	"errors"
	"log"
)

// GetHeader — 根据区块哈希从 MySQL 查询区块头，事务隔离级别为 ReadCommitted
func (hs *HeaderStorageController) GetHeader(hash string) (*pb.HeaderInProto, error) {
	if hash == "" {
		return nil, errors.New("hash is empty")
	}

	ctx := context.Background()

	// 从连接池获取连接
	res, err := hs.Pool.GetResource(ctx, ctx)
	if err != nil {
		return nil, errors.New("failed to get db connection: " + err.Error())
	}
	defer hs.Pool.PutResource(ctx, res)
	conn := res.Conn // *sql.DB

	// 开启只读事务
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  true,
	})
	if err != nil {
		return nil, errors.New("failed to begin transaction: " + err.Error())
	}
	defer func() {
		_ = tx.Rollback() // 查询后回滚
	}()

	// 查询区块头
	query := `
		SELECT prev_hash, version, hash, timestamp, nonce, merkle, chain_name
		FROM block_headers
		WHERE hash = ?
	`
	row := tx.QueryRowContext(ctx, query, hash)

	var header pb.HeaderInProto
	var chainName string
	err = row.Scan(
		&header.PrevHash,
		&header.Version,
		&header.Hash,
		&header.Timestamp,
		&header.Nonce,
		&header.Merkle,
		&chainName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("header not found for hash: " + hash)
		}
		log.Printf("GetHeader query failed: %v", err)
		return nil, errors.New("query failed: " + err.Error())
	}

	// 可以校验链名匹配
	if chainName != hs.ChainName {
		log.Printf("GetHeader warning: chain_name mismatch (%s != %s)", chainName, hs.ChainName)
	}

	return &header, nil
}
