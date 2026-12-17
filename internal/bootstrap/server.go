package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/erzsebet-l/meter-billing/internal/api/billing_service_api"
	"github.com/erzsebet-l/meter-billing/internal/api/meter_service_api"
	"github.com/erzsebet-l/meter-billing/internal/consumer"
	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
	meterpb "github.com/erzsebet-l/meter-billing/internal/pb/meter"
	"github.com/go-chi/chi/v5"
	"google.golang.org/grpc"
)

func AppRunGateway(address string, router *chi.Mux) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := &http.Server{Addr: address, Handler: router, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	slog.Info("шлюз API запущен", "адрес", address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("шлюз API остановлен: %w", err)
	}
	return nil
}

func AppRunMeter(address string, api *meter_service_api.MeterServiceAPI) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	slog.Info("служба учёта показаний запущена", "адрес", address)
	return RunGRPC(ctx, address, func(server *grpc.Server) {
		meterpb.RegisterMeterServiceServer(server, api)
	})
}

func AppRunBilling(address string, api *billing_service_api.BillingServiceAPI, consumer *reading_consumer.Consumer) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		if err := consumer.Consume(ctx); err != nil && ctx.Err() == nil {
			slog.Error("потребитель Kafka службы расчётов остановлен", "ошибка", err)
		}
	}()
	slog.Info("служба расчётов запущена", "адрес", address)
	return RunGRPC(ctx, address, func(server *grpc.Server) {
		billingpb.RegisterBillingServiceServer(server, api)
	})
}
