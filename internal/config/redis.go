package config

import (
	log "ws/internal/utils"

	"github.com/redis/go-redis/v9"
)

var GoRedis *redis.Client

func NewRedis() {
	GoRedis = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})

	log.Info("Redis connected successfully")
}
