package db

import (
	"log"

	"github.com/go-redis/redis"
)

// 全局Redis客户端对象
var RedisClient *redis.Client

func InitRedis()  {
	RedisClient = redis.NewClient(
		&redis.Options{
			Addr:     "192.168.116.100:6379",
			Password: "", // no password set
			DB:       0,  // use default DB
		},
	)

	_, err := RedisClient.Ping().Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
}