package rediscache

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(addr string) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("connect to Redis: %w", err)
	}

	return &RedisCache{client: client}, nil
}

func (cache *RedisCache) Set(ctx context.Context, key string, value string) error {
	if err := cache.client.Set(ctx, key, value, 0).Err(); err != nil {
		return fmt.Errorf("write Redis key %q: %w", key, err)
	}
	return nil
}

func (cache *RedisCache) Get(ctx context.Context, key string) (string, error) {
	value, err := cache.client.Get(ctx, key).Result()
	if err != nil {
		return "", fmt.Errorf("read Redis key %q: %w", key, err)
	}
	return value, nil
}
