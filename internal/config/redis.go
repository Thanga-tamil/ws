package config

import (
	"context"
	log "ws/internal/utils"

	"github.com/redis/go-redis/v9"
)

var GoRedis *redis.Client

func NewRedis() {
	GoRedis = redis.NewClient(&redis.Options{
		Addr:     "172.17.0.1:6379",
		Password: "", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})

	pong, err := GoRedis.Ping(context.Background()).Result()
	if err != nil {
		panic(err.Error())
	}
	if pong == "PONG" {
		panic("Unable to reach REDIS")
	}

	log.Info("Redis connected successfully")
}
