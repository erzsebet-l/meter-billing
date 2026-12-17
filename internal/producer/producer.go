package reading_producer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func New(brokers []string, topicName string) *Producer {
	return &Producer{writer: &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  topicName,
		Balancer:               &kafka.Hash{},
		AllowAutoTopicCreation: true,
	}}
}

func (p *Producer) Produce(ctx context.Context, event models.ReadingEvent) error {
	value, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("не удалось сериализовать событие показания: %w", err)
	}
	if err := p.writer.WriteMessages(ctx, kafka.Message{Key: []byte(event.MeterID), Value: value}); err != nil {
		return fmt.Errorf("не удалось отправить событие показания в Kafka: %w", err)
	}
	return nil
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
