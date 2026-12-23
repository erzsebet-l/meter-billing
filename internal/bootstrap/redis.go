package bootstrap

import (
	"fmt"
	"log"

	"github.com/erzsebet-l/meter-billing/config"
	"github.com/erzsebet-l/meter-billing/internal/storage/rediscache"
)

func InitRedisCache(cfg *config.Config) *rediscache.RedisCache {
	addr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
	cache, err := rediscache.NewRedisCache(addr)
	if err != nil {
		log.Panicf("ошибка инициализации Redis: %v", err)
	}
	return cache
}
