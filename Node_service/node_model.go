package Node_service

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
	pool "github.com/sukasukasuka123/TemplatePoolByGO"
)

// Role 节点角色类型，定义节点在网络中的职责
type Role string

const (
	Root       Role = "root"       // 根节点：负责管理全局共识与治理
	Manager    Role = "manager"    // 管理节点：负责中层节点调度与状态同步
	Member     Role = "member"     // 普通节点：负责存储、转发、验证交易
	MemberLite Role = "memberLite" // 轻量节点：仅保存区块头或部分数据
)

// Node 定义区块链节点结构
type Node struct {
	// ===== 基本网络信息 =====
	Addr             string // 节点 IP 地址或主机名
	Port             int    // 节点监听端口
	Protocol         string // 通信协议类型，如 "tcp"、"ws"、"grpc"
	Role             Role   // 节点角色，用于权限与调度判断
	NodeHash         string // 节点唯一标识（通常为公钥或地址哈希）
	Version          string // 节点软件版本，用于协议兼容性检查
	ChainAffiliation string // 节点所属链 ID 或名称，用于多链场景下区分归属

	// ===== 身份认证信息 =====
	PublicKey string // 节点的公钥，用于签名验证与身份识别
	Signature string // 节点注册时对自身信息的签名，防止伪造身份

	// ===== 状态与健康信息 =====
	LastSeen        int64 // 最后一次收到心跳包或通信的时间戳（Unix秒）
	IsAlive         bool  // 节点当前是否存活（通过心跳检测确定）
	BlockHeight     int64 // 当前节点的本地区块高度，用于判断是否落后
	Syncing         bool  // 是否正在同步区块数据
	Latency         int64 // 最近一次心跳检测的延迟（毫秒）
	ConnectionCount int   // 当前与邻居节点的连接数量，衡量负载程度

	// ===== 共识与资源信息 =====
	Stake      int64   // 节点的质押金额（PoS/DPoS 场景使用）
	Reputation float64 // 节点信誉值，反映其长期稳定性与行为历史
	CpuUsage   float64 // 当前 CPU 占用率（%），用于健康监控
	MemUsage   float64 // 当前内存占用率（%），用于资源调度

	// ===== 网络与通信组件 =====
	rdbPool        *pool.Pool[*redis.Client] // Redis 连接池，用于节点状态和网络信息的暂存与共享
	BeatChan       chan struct{}             // 心跳信号通道，用于周期性检测节点是否在线
	NeighborSocket chan Neighbor             // 邻居节点通道，存放与本节点相邻的节点信息
	MsgChan        chan Message              // 节点间消息通道，用于转发交易、同步状态或广播区块
	CancelChan     chan struct{}             // 关闭节点服务的控制信号（优雅退出）

	// ===== 日志 =====
	Logger *log.Logger // 节点独立日志记录器，方便定位单节点事件

	// ===== 其他功能模块 =====
	ctx context.Context // 节点上下文，用于管理生命周期和传递全局信息
}

// Neighbor 定义邻居节点信息，用于维护节点拓扑结构
type Neighbor struct {
	Addr string `json:"addr"` // 邻居节点地址
	Port int    `json:"port"` // 邻居节点端口
	Hash string `json:"hash"` // 邻居节点哈希值
	Role Role   `json:"role"` // 邻居节点角色
}

// Message 可定义为节点间通信的数据结构
type Message struct {
	From    string      // 发送节点哈希或地址
	To      string      // 目标节点哈希或地址
	Type    string      // 消息类型，如 "heartbeat"、"blockSync"、"transaction"
	Payload interface{} // 消息主体内容
}

type RegisterInfo struct {
	Port int  `json:"port"` // 节点监听端口
	Role Role `json:"role"` // 节点角色，用于权限与调度判断
}
