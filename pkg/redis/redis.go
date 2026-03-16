package redis

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type Config interface {
	RedisAddr() string
	RedisPassword() string
	RedisDB() int
}

func NewRedis(ctx context.Context, cfg Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr(),
		Password: cfg.RedisPassword(),
		DB:       cfg.RedisDB(),
	})
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		return nil, err
	}
	return rdb, nil
}
