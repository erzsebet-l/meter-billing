package bootstrap

import (
	"context"

	"github.com/erzsebet-l/meter-billing/config"
	"github.com/erzsebet-l/meter-billing/internal/models"
	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing_api"
	"github.com/erzsebet-l/meter-billing/internal/producer/meter_readings_producer"
	billingService "github.com/erzsebet-l/meter-billing/internal/services/meterService"
	"github.com/erzsebet-l/meter-billing/internal/storage/pgstorage"
	"github.com/erzsebet-l/meter-billing/internal/storage/rediscache"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type billingClient struct {
	client billingpb.BillingServiceClient
}

func InitBillingClient(cfg *config.Config) *billingClient {
	conn, err := grpc.NewClient(cfg.MeterServiceSettings.BillingGRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic("ошибка подключения к Billing по gRPC: " + err.Error())
	}
	return &billingClient{
		client: billingpb.NewBillingServiceClient(conn),
	}
}

func (client *billingClient) CalculateNow(ctx context.Context, reading *models.Reading) (float64, error) {
	response, err := client.client.CalculateNow(ctx, &billingpb.CalculateNowRequest{
		MeterId:       reading.MeterID,
		CurrentValue:  reading.Value,
		PreviousValue: reading.PreviousValue,
		HasPrevious:   reading.HasPrevious,
	})
	if err != nil {
		return 0, err
	}
	return response.Amount, nil
}

func InitMeterService(storage *pgstorage.PGStorage, cache *rediscache.RedisCache, producer *meter_readings_producer.MeterReadingsProducer, client *billingClient) *billingService.MeterService {
	return billingService.NewMeterService(storage, cache, producer, client)
}
