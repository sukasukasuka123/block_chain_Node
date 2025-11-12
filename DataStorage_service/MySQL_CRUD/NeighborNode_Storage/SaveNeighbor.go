package NeighborNode_Storage

import (
	pb "block_chain_Node/proto/Node"
	"context"
	"errors"
)

// SaveNeighbor — 保存邻居节点
func (c *NeighborNodeController) SaveNeighbor(ctx context.Context, n *pb.NeighborInProto) (*pb.StorageResponseInProto, error) {
	if n == nil {
		return &pb.StorageResponseInProto{Success: false, Message: "neighbor is nil"}, errors.New("neighbor is nil")
	}

	res, err := c.Pool.GetResource(ctx, ctx)
	if err != nil {
		return &pb.StorageResponseInProto{Success: false, Message: "failed to get db connection"}, err
	}
	defer c.Pool.PutResource(ctx, res)
	db := res.Conn

	query := `
	INSERT INTO neighbors (hash, addr, port, role)
	VALUES (?, ?, ?, ?)
	ON DUPLICATE KEY UPDATE
		addr=VALUES(addr), port=VALUES(port), role=VALUES(role)
	`

	_, err = db.ExecContext(ctx, query, n.Hash, n.Addr, n.Port, n.Role)
	if err != nil {
		return &pb.StorageResponseInProto{Success: false, Message: err.Error()}, err
	}

	return &pb.StorageResponseInProto{Success: true, Message: "neighbor saved"}, nil
}
