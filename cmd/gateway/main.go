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

	gatewayAPI, err := bootstrap.InitGatewayAPI(cfg)
	if err != nil {
		panic(err)
	}

	if err := bootstrap.AppRunGateway(cfg.Gateway.HTTPAddr, gatewayAPI); err != nil {
		panic(err)
	}
}
