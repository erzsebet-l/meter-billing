package bootstrap

import (
	"context"
	"fmt"

	"github.com/erzsebet-l/meter-billing/config"
	"github.com/erzsebet-l/meter-billing/internal/storage/redisstorage"
)

func InitRedisStorage(cfg *config.Config) *redisstorage.Storage {
	address := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
	storage, err := redisstorage.New(context.Background(), address)
	if err != nil {
		panic(fmt.Errorf("ошибка инициализации Redis: %w", err))
	}
	return storage
}
