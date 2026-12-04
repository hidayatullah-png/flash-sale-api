package config

import (
	"os"
	"strings"

	"github.com/hibiken/asynq"
)

func NewAsynqRedisOpt() asynq.RedisClientOpt {
	addr := strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	if addr == "" {
		addr = "localhost:6379"
	}

	return asynq.RedisClientOpt{
		Addr:     addr,
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	}
}
