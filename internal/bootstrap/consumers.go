package bootstrap

import (
	"fmt"

	"github.com/erzsebet-l/meter-billing/config"
	"github.com/erzsebet-l/meter-billing/internal/consumer"
	"github.com/erzsebet-l/meter-billing/internal/services/processors/reading_processor"
)

func InitReadingConsumer(cfg *config.Config, processor *reading_processor.Processor) *reading_consumer.Consumer {
	brokers := []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)}
	return reading_consumer.New(brokers, cfg.Kafka.ReadingTopic, cfg.Kafka.BillingGroup, processor)
}
