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
	billingClientConn, billingClient := bootstrap.InitBillingClient(cfg)
	defer billingClientConn.Close()
	readingProducer := bootstrap.InitReadingProducer(cfg)
	defer readingProducer.Close()

	meterService := bootstrap.InitMeterService(postgresStorage, redisStorage, billingClient, readingProducer)
	meterAPI := bootstrap.InitMeterServiceAPI(meterService)
	if err := bootstrap.AppRunMeter(cfg.MeterServiceSettings.GRPCAddr, meterAPI); err != nil {
		panic(err)
	}
}
