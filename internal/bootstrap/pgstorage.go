package bootstrap

import (
	"context"
	"fmt"

	"github.com/erzsebet-l/meter-billing/config"
	"github.com/erzsebet-l/meter-billing/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.Storage {
	connectionString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.Username, cfg.Database.Password, cfg.Database.Host,
		cfg.Database.Port, cfg.Database.DBName, cfg.Database.SSLMode)
	storage, err := pgstorage.New(context.Background(), connectionString)
	if err != nil {
		panic(fmt.Errorf("ошибка инициализации базы данных: %w", err))
	}
	return storage
}
