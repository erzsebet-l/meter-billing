package bootstrap

import (
	"context"
	"fmt"
	"net/http"

	"github.com/erzsebet-l/meter-billing/config"
	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
	meterpb "github.com/erzsebet-l/meter-billing/internal/pb/meter"
	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func InitGatewayAPI(cfg *config.Config) (*chi.Mux, error) {
	ctx := context.Background()
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := meterpb.RegisterMeterServiceHandlerFromEndpoint(ctx, mux, cfg.Gateway.MeterGRPCAddr, opts); err != nil {
		return nil, fmt.Errorf("не удалось подключить HTTP-шлюз к службе учёта показаний: %w", err)
	}
	if err := billingpb.RegisterBillingServiceHandlerFromEndpoint(ctx, mux, cfg.Gateway.BillingGRPCAddr, opts); err != nil {
		return nil, fmt.Errorf("не удалось подключить HTTP-шлюз к службе расчётов: %w", err)
	}
	router := chi.NewRouter()
	router.Get("/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, cfg.Gateway.SwaggerPath)
	})
	router.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("/openapi.json")))
	router.Mount("/", mux)
	return router, nil
}
