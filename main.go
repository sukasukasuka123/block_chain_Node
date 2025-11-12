package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr:     "127.0.0.1:6379", // 修改为你的 Redis 地址
		Password: "",               // 如果有密码请填写
		DB:       0,
	})

	// 测试连接
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		panic(fmt.Errorf("Redis 连接失败: %v", err))
	}
	fmt.Println("✅ Redis 连接成功")

	// ========== 1️⃣ String 测试 ==========
	fmt.Println("\n🔹 测试 String 类型")
	key := "user:token"
	err := rdb.Set(ctx, key, "abc123xyz", 10*time.Second).Err()
	time.Sleep(11 * time.Second) // 等待过期
	if err != nil {
		fmt.Println("❌ 写入 String 失败:", err)
	} else {
		val, _ := rdb.Get(ctx, key).Result()
		fmt.Println("✅ String 值:", val)
	}

	// ========== 2️⃣ Hash 测试 ==========
	fmt.Println("\n🔹 测试 Hash 类型")
	hashKey := "user:1001"
	err = rdb.HSet(ctx, hashKey, map[string]interface{}{
		"name": "Ziran",
		"age":  20,
		"role": "developer",
	}).Err()
	if err != nil {
		fmt.Println("❌ 写入 Hash 失败:", err)
	} else {
		vals, _ := rdb.HGetAll(ctx, hashKey).Result()
		fmt.Println("✅ Hash 内容:")
		for field, value := range vals {
			fmt.Printf("   - %s: %s\n", field, value)
		}
	}

	// ========== 3️⃣ List 测试 ==========
	fmt.Println("\n🔹 测试 List 类型")
	listKey := "task:queue"
	rdb.Del(ctx, listKey) // 先清空
	tasks := []string{"taskA", "taskB", "taskC"}
	for _, t := range tasks {
		rdb.RPush(ctx, listKey, t)
	}
	length, _ := rdb.LLen(ctx, listKey).Result()
	fmt.Println("✅ List 长度:", length)

	fmt.Println("✅ List 所有元素:")
	all, _ := rdb.LRange(ctx, listKey, 0, -1).Result()
	for i, v := range all {
		fmt.Printf("   [%d] %s\n", i, v)
	}

	time.Sleep(2 * time.Second) // 等待过期
	// ========== 清理 ==========
	rdb.Del(ctx, key, hashKey, listKey)
	fmt.Println("\n🧹 测试数据清理完成")
}
