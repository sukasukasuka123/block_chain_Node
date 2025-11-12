package NeighborNode_Storage

import (
	pb "block_chain_Node/proto/Node"
	"context"
	"database/sql"
	"errors"
)

// GetNode — 查询节点信息
func (c *NeighborNodeController) GetNode(ctx context.Context, req *pb.NodeInfoInProto) (*pb.NodeInfoInProto, error) {
	if req.NodeHash == "" {
		return nil, errors.New("node_hash is empty")
	}

	res, err := c.Pool.GetResource(ctx, ctx)
	if err != nil {
		return nil, errors.New("failed to get db connection: " + err.Error())
	}
	defer c.Pool.PutResource(ctx, res)
	db := res.Conn

	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	query := `
	SELECT addr, port, protocol, role, version, chain_affiliation,
	       public_key, signature, last_seen, is_alive, block_height, syncing,
	       latency, connection_count, stake, reputation, cpu_usage, mem_usage
	FROM nodes WHERE node_hash = ?
	`
	row := tx.QueryRowContext(ctx, query, req.NodeHash)

	var node pb.NodeInfoInProto
	node.NodeHash = req.NodeHash
	err = row.Scan(
		&node.Addr, &node.Port, &node.Protocol, &node.Role, &node.Version,
		&node.ChainAffiliation, &node.PublicKey, &node.Signature,
		&node.LastSeen, &node.IsAlive, &node.BlockHeight, &node.Syncing,
		&node.Latency, &node.ConnectionCount, &node.Stake, &node.Reputation,
		&node.CpuUsage, &node.MemUsage,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("node not found: " + req.NodeHash)
		}
		return nil, err
	}

	return &node, nil
}
