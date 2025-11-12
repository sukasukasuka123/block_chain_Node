package NeighborNode_Storage

import (
	pb "block_chain_Node/proto/Node"
	"context"
	"database/sql"
	"errors"
	"log"
)

// SaveNode — 保存节点信息
func (c *NeighborNodeController) SaveNode(ctx context.Context, node *pb.NodeInfoInProto) (*pb.StorageResponseInProto, error) {
	if node == nil {
		return &pb.StorageResponseInProto{Success: false, Message: "node is nil"}, errors.New("node is nil")
	}

	res, err := c.Pool.GetResource(ctx, ctx)
	if err != nil {
		return &pb.StorageResponseInProto{Success: false, Message: "failed to get db connection"}, err
	}
	defer c.Pool.PutResource(ctx, res)
	db := res.Conn

	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return &pb.StorageResponseInProto{Success: false, Message: "failed to begin transaction"}, err
	}
	defer func() { _ = tx.Rollback() }()

	query := `
	INSERT INTO nodes (
		node_hash, addr, port, protocol, role, version, chain_affiliation,
		public_key, signature, last_seen, is_alive, block_height, syncing,
		latency, connection_count, stake, reputation, cpu_usage, mem_usage
	)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON DUPLICATE KEY UPDATE
		addr=VALUES(addr),
		port=VALUES(port),
		protocol=VALUES(protocol),
		role=VALUES(role),
		version=VALUES(version),
		chain_affiliation=VALUES(chain_affiliation),
		public_key=VALUES(public_key),
		signature=VALUES(signature),
		last_seen=VALUES(last_seen),
		is_alive=VALUES(is_alive),
		block_height=VALUES(block_height),
		syncing=VALUES(syncing),
		latency=VALUES(latency),
		connection_count=VALUES(connection_count),
		stake=VALUES(stake),
		reputation=VALUES(reputation),
		cpu_usage=VALUES(cpu_usage),
		mem_usage=VALUES(mem_usage)
	`

	_, err = tx.ExecContext(ctx, query,
		node.NodeHash, node.Addr, node.Port, node.Protocol, node.Role,
		node.Version, node.ChainAffiliation, node.PublicKey, node.Signature,
		node.LastSeen, node.IsAlive, node.BlockHeight, node.Syncing,
		node.Latency, node.ConnectionCount, node.Stake, node.Reputation,
		node.CpuUsage, node.MemUsage,
	)
	if err != nil {
		log.Printf("SaveNode failed: %v", err)
		return &pb.StorageResponseInProto{Success: false, Message: err.Error()}, err
	}

	if err := tx.Commit(); err != nil {
		return &pb.StorageResponseInProto{Success: false, Message: "commit failed: " + err.Error()}, err
	}

	return &pb.StorageResponseInProto{Success: true, Message: "node saved successfully"}, nil
}
