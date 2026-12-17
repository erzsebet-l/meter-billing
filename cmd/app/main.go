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

	switch os.Getenv("APP_SERVICE") {
	case "gateway":
		gatewayAPI, err := bootstrap.InitGatewayAPI(cfg)
		if err != nil {
			panic(err)
		}
		if err := bootstrap.AppRunGateway(cfg.Gateway.HTTPAddr, gatewayAPI); err != nil {
			panic(err)
		}
	case "meter":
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
	case "billing":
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
	default:
		panic("переменная APP_SERVICE должна иметь значение gateway, meter или billing")
	}
}
