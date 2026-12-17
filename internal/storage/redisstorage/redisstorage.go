package redisstorage

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type Storage struct{ client *redis.Client }

func New(ctx context.Context, address string) (*Storage, error) {
	client := redis.NewClient(&redis.Options{Addr: address})
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("не удалось подключиться к Redis: %w", err)
	}
	return &Storage{client: client}, nil
}

func (s *Storage) Close() error { return s.client.Close() }
