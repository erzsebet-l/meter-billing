package meter_readings_producer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/segmentio/kafka-go"
)

type MeterReadingsProducer struct {
	writer *kafka.Writer
}

func NewMeterReadingsProducer(brokers []string, topicName string) *MeterReadingsProducer {
	return &MeterReadingsProducer{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Topic:    topicName,
			Balancer: &kafka.Hash{},
		},
	}
}

func (producer *MeterReadingsProducer) PublishReading(ctx context.Context, reading *models.Reading) error {
	message, err := json.Marshal(reading)
	if err != nil {
		return fmt.Errorf("не удалось преобразовать показание для Kafka: %w", err)
	}

	err = producer.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(reading.MeterID),
		Value: message,
	})
	if err != nil {
		return fmt.Errorf("не удалось отправить показание в Kafka: %w", err)
	}
	return nil
}
