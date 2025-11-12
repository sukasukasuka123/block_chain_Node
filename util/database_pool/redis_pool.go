package database_pool

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// RedisControl 实现泛型池控制接口
type RedisControl struct{}

func (c *RedisControl) Create() (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	_, err := rdb.Ping(context.Background()).Result()
	return rdb, err
}

func (c *RedisControl) Reset(conn *redis.Client) error { return nil }
func (c *RedisControl) Close(conn *redis.Client) error { return conn.Close() }
func (c *RedisControl) Ping(conn *redis.Client) error {
	_, err := conn.Ping(context.Background()).Result()
	return err
}
