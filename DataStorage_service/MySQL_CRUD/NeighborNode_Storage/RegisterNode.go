package NeighborNode_Storage

import (
	pb "block_chain_Node/proto/Node"
	"context"
	"errors"
	"log"
	"time"
)

// RegisterNode — 注册节点
func (c *NeighborNodeController) RegisterNode(ctx context.Context, req *pb.RegisterInfoInProto) (*pb.StorageResponseInProto, error) {
	if req == nil {
		return &pb.StorageResponseInProto{Success: false, Message: "request is nil"}, errors.New("request is nil")
	}

	// 模拟注册逻辑：生成随机哈希或标记时间
	log.Printf("Registering new node on port %d with role %v", req.Port, req.Role)
	time.Sleep(100 * time.Millisecond)

	return &pb.StorageResponseInProto{
		Success: true,
		Message: "node registered successfully",
	}, nil
}
