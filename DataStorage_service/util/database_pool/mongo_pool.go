package database_pool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoConfig 表示配置文件中 MongoDB 的字段
type MongoConfig struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Database    string `json:"database"`
	MaxPoolSize uint64 `json:"max_pool_size"`
}

// MongoControl 控制结构体
type MongoControl struct {
	Config MongoConfig
}

// LoadConfig 从配置文件加载 MongoDB 配置信息
func (c *MongoControl) LoadConfig(path string) error {
	file, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg map[string]MongoConfig
	if err := json.Unmarshal(file, &cfg); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 假设配置文件块名为 Transaction_MongoDB
	c.Config = cfg["Transaction_MongoDB"]
	return nil
}

// Create 创建 MongoDB 连接
func (c *MongoControl) Create() (*mongo.Client, error) {
	conf := c.Config
	uri := fmt.Sprintf("mongodb://%s:%d", conf.Host, conf.Port)

	clientOptions := options.Client().ApplyURI(uri)
	if conf.MaxPoolSize > 0 {
		clientOptions.SetMaxPoolSize(conf.MaxPoolSize)
	}

	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		return nil, err
	}
	return client, nil
}

// Close 关闭 MongoDB 客户端连接
func (c *MongoControl) Close(client *mongo.Client) error {
	return client.Disconnect(context.Background())
}

// Ping 检查 MongoDB 连接是否正常
func (c *MongoControl) Ping(client *mongo.Client) error {
	return client.Ping(context.Background(), nil)
}

// Reset 预留的重置函数
func (c *MongoControl) Reset(client *mongo.Client) error { return nil }
