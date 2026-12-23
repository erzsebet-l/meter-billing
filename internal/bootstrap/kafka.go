package bootstrap

import (
	"fmt"

	"github.com/erzsebet-l/meter-billing/config"
	"github.com/erzsebet-l/meter-billing/internal/consumer/meter_readings_consumer"
	"github.com/erzsebet-l/meter-billing/internal/producer/meter_readings_producer"
	meterReadingsProcessor "github.com/erzsebet-l/meter-billing/internal/services/processors/meter_readings_processor"
)

func InitMeterReadingsProducer(cfg *config.Config) *meter_readings_producer.MeterReadingsProducer {
	address := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	return meter_readings_producer.NewMeterReadingsProducer([]string{address}, cfg.Kafka.MeterReadingsTopic)
}

func InitBillingConsumer(cfg *config.Config, processor *meterReadingsProcessor.MeterReadingsProcessor) *meter_readings_consumer.MeterReadingsConsumer {
	address := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	return meter_readings_consumer.NewMeterReadingsConsumer(processor, []string{address}, cfg.Kafka.MeterReadingsTopic)
}
