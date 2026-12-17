package main

import (
	"fmt"
	"os"

	"github.com/erzsebet-l/meter-billing/config"
	"github.com/erzsebet-l/meter-billing/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("не удалось загрузить конфигурацию: %v", err))
	}

	postgresStorage := bootstrap.InitPGStorage(cfg)
	defer postgresStorage.Close()
	redisStorage := bootstrap.InitRedisStorage(cfg)
	defer redisStorage.Close()

	billingService := bootstrap.InitBillingService(postgresStorage, redisStorage)
	readingProcessor := bootstrap.InitReadingProcessor(billingService)
	readingConsumer := bootstrap.InitReadingConsumer(cfg, readingProcessor)
	billingAPI := bootstrap.InitBillingServiceAPI(billingService)
	if err := bootstrap.AppRunBilling(cfg.BillingServiceSettings.GRPCAddr, billingAPI, readingConsumer); err != nil {
		panic(err)
	}
}



