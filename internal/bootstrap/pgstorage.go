package bootstrap

import (
	"fmt"
	"log"

	"github.com/erzsebet-l/meter-billing/config"
	"github.com/erzsebet-l/meter-billing/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGStorage {
	connectionString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s",
		cfg.Database.Username, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)

	storage, err := pgstorage.NewPGStorage(connectionString)
	if err != nil {
		log.Panicf("ошибка инициализации БД: %v", err)
	}

	if err := storage.InitTables(); err != nil {
		log.Panicf("ошибка создания таблиц: %v", err)
	}
	return storage
}
