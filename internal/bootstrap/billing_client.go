package bootstrap

import (
	"fmt"

	"github.com/erzsebet-l/meter-billing/config"
	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func InitBillingClient(cfg *config.Config) (*grpc.ClientConn, billingpb.BillingServiceClient) {
	conn, err := grpc.NewClient(cfg.MeterServiceSettings.BillingGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(fmt.Errorf("не удалось подключиться к службе расчётов: %w", err))
	}
	return conn, billingpb.NewBillingServiceClient(conn)
}
