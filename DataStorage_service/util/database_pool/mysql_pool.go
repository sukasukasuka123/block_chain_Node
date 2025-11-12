package database_pool

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

// MySQLConfig 表示配置文件中 MySQL 的字段
type MySQLConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
	Charset  string `json:"charset"`
}

// MySQLControl 控制结构体
type MySQLControl struct {
	Config MySQLConfig
}

// LoadConfig 从指定路径加载配置
func (c *MySQLControl) LoadConfig(path string) error {
	file, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg map[string]MySQLConfig
	if err := json.Unmarshal(file, &cfg); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 这里假设配置文件中对应块名为 BlockStorage_MySQL
	c.Config = cfg["BlockStorage_MySQL"]
	return nil
}

// Create 创建 MySQL 连接
func (c *MySQLControl) Create() (*sql.DB, error) {
	conf := c.Config
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		conf.User, conf.Password, conf.Host, conf.Port, conf.Database, conf.Charset,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	return db, nil
}

// Close 关闭 MySQL 连接
func (c *MySQLControl) Close(db *sql.DB) error {
	return db.Close()
}

// Ping 检查 MySQL 连接是否正常
func (c *MySQLControl) Ping(db *sql.DB) error {
	return db.Ping()
}

// Reset 预留的重置函数
func (c *MySQLControl) Reset(db *sql.DB) error {
	return nil
}
