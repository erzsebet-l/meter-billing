package meter_readings_consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/segmentio/kafka-go"
)

func (consumer *MeterReadingsConsumer) Consume(ctx context.Context) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           consumer.kafkaBroker,
		GroupID:           "billing_group",
		Topic:             consumer.topicName,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
	})
	defer reader.Close()

	for {
		message, err := reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Error("ошибка чтения сообщения Kafka", "error", err)
			continue
		}
		var reading models.Reading
		if err := json.Unmarshal(message.Value, &reading); err != nil {
			slog.Error("не удалось разобрать показание из Kafka", "error", err)
			continue
		}

		if err := consumer.processor.Handle(ctx, &reading); err != nil {
			slog.Error("не удалось обработать показание", "error", err)
		}
	}
}
