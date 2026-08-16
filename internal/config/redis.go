package config

import (
	"context"
	log "ws/internal/logger"
	"github.com/redis/go-redis/v9"
)

var GoRedis *redis.Client
var ctx = context.Background()

func NewRedis() {
	GoRedis = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // 172.17.0.1
		Password: "root", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})

	pong, err := GoRedis.Ping(ctx).Result()
	if err != nil {
		panic(err.Error())
	}
	log.Info("Redis connected successfully")
	log.Debug("PING -> ", pong)
}
