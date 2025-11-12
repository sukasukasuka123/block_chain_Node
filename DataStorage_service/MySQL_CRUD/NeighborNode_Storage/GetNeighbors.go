package NeighborNode_Storage

import (
	pb "block_chain_Node/proto/Node"
)

// GetNeighbors — 流式返回邻居节点信息
func (c *NeighborNodeController) GetNeighbors(req *pb.NodeInfoInProto, stream pb.NodeStorageService_GetNeighborsServer) error {
	ctx := stream.Context()
	res, err := c.Pool.GetResource(ctx, ctx)
	if err != nil {
		return err
	}
	defer c.Pool.PutResource(ctx, res)
	db := res.Conn

	rows, err := db.QueryContext(ctx, "SELECT addr, port, hash, role FROM neighbors")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var n pb.NeighborInProto
		if err := rows.Scan(&n.Addr, &n.Port, &n.Hash, &n.Role); err != nil {
			return err
		}
		if err := stream.Send(&n); err != nil {
			return err
		}
	}
	return rows.Err()
}
