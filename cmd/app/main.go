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
		panic(fmt.Sprintf("ошибка загрузки конфигурации: %v", err))
	}

	pgStorage := bootstrap.InitPGStorage(cfg)
	redisCache := bootstrap.InitRedisCache(cfg)
	meterReadingsProducer := bootstrap.InitMeterReadingsProducer(cfg)
	billingClient := bootstrap.InitBillingClient(cfg)
	billingService := bootstrap.InitBillingService(pgStorage, redisCache)
	meterService := bootstrap.InitMeterService(pgStorage, redisCache, meterReadingsProducer, billingClient)
	meterReadingsProcessor := bootstrap.InitMeterReadingsProcessor(billingService)
	billingConsumer := bootstrap.InitBillingConsumer(cfg, meterReadingsProcessor)
	meterAPI := bootstrap.InitMeterServiceAPI(meterService)
	billingAPI := bootstrap.InitBillingServiceAPI(billingService)
	bootstrap.AppRun(meterAPI, billingAPI, billingConsumer, cfg)
}
