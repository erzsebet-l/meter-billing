package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	"github.com/erzsebet-l/meter-billing/config"
	billingapi "github.com/erzsebet-l/meter-billing/internal/api/billing_api"
	meterapi "github.com/erzsebet-l/meter-billing/internal/api/meter_api"
	"github.com/erzsebet-l/meter-billing/internal/consumer/meter_readings_consumer"
	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing_api"
	meterpb "github.com/erzsebet-l/meter-billing/internal/pb/meter_api"
	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRun(meterServiceAPI *meterapi.MeterAPI, billingServiceAPI *billingapi.BillingAPI, consumer *meter_readings_consumer.MeterReadingsConsumer, cfg *config.Config) {
	go consumer.Consume(context.Background())

	go func() {
		if err := runMeterGRPCServer(meterServiceAPI, cfg); err != nil {
			panic(fmt.Errorf("ошибка запуска gRPC-сервера Meter: %w", err))
		}
	}()

	go func() {
		if err := runBillingGRPCServer(billingServiceAPI, cfg); err != nil {
			panic(fmt.Errorf("ошибка запуска gRPC-сервера Billing: %w", err))
		}
	}()

	if err := runGatewayServer(cfg); err != nil {
		panic(fmt.Errorf("ошибка запуска HTTP gateway: %w", err))
	}
}

func runMeterGRPCServer(api *meterapi.MeterAPI, cfg *config.Config) error {
	address := fmt.Sprintf(":%d", cfg.MeterServiceSettings.GRPCPort)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	server := grpc.NewServer()
	meterpb.RegisterMeterServiceServer(server, api)
	slog.Info("Meter gRPC server запущен", "address", address)
	return server.Serve(listener)
}

func runBillingGRPCServer(api *billingapi.BillingAPI, cfg *config.Config) error {
	address := fmt.Sprintf(":%d", cfg.BillingServiceSettings.GRPCPort)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	server := grpc.NewServer()
	billingpb.RegisterBillingServiceServer(server, api)
	slog.Info("Billing gRPC server запущен", "address", address)
	return server.Serve(listener)
}

func runGatewayServer(cfg *config.Config) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	swaggerPath := os.Getenv("swaggerPath")
	if swaggerPath == "" {
		return fmt.Errorf("переменная окружения swaggerPath не задана")
	}

	if _, err := os.Stat(swaggerPath); err != nil {
		return fmt.Errorf("не удалось найти Swagger-файл %q: %w", swaggerPath, err)
	}

	router := chi.NewRouter()

	router.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})

	router.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux()
	dialOptions := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	if err := meterpb.RegisterMeterServiceHandlerFromEndpoint(ctx, mux, cfg.APIGatewaySettings.MeterGRPCAddress, dialOptions); err != nil {
		return fmt.Errorf("не удалось подключить Meter к gateway: %w", err)
	}

	if err := billingpb.RegisterBillingServiceHandlerFromEndpoint(ctx, mux, cfg.APIGatewaySettings.BillingGRPCAddress, dialOptions); err != nil {
		return fmt.Errorf("не удалось подключить Billing к gateway: %w", err)
	}

	router.Mount("/", mux)
	address := fmt.Sprintf(":%d", cfg.APIGatewaySettings.HTTPPort)
	slog.Info("gRPC-Gateway запущен", "address", address)
	return http.ListenAndServe(address, router)
}
