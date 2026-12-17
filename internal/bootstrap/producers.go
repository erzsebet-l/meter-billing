package bootstrap

import (
	"fmt"

	"github.com/erzsebet-l/meter-billing/config"
	"github.com/erzsebet-l/meter-billing/internal/producer"
)

func InitReadingProducer(cfg *config.Config) *reading_producer.Producer {
	brokers := []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)}
	return reading_producer.New(brokers, cfg.Kafka.ReadingTopic)
}
