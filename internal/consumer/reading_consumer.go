package reading_consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/segmentio/kafka-go"
)

type processor interface {
	Handle(context.Context, models.ReadingEvent) error
}

type Consumer struct {
	reader    *kafka.Reader
	processor processor
}

func New(brokers []string, topic, groupID string, processor processor) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:                brokers,
			Topic:                  topic,
			GroupID:                groupID,
			WatchPartitionChanges:  true,
			PartitionWatchInterval: 5 * time.Second,
		}),
		processor: processor,
	}
}

func (c *Consumer) Consume(ctx context.Context) error {
	defer c.reader.Close()

	for {
		message, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			slog.Error("не удалось прочитать сообщение из Kafka", "ошибка", err)
			continue
		}

		var event models.ReadingEvent
		if err := json.Unmarshal(message.Value, &event); err != nil {
			slog.Error("не удалось разобрать событие показания", "ошибка", err)
			continue
		}

		if err := c.processor.Handle(ctx, event); err != nil {
			slog.Error("не удалось обработать событие показания", "ошибка", err)
		}
	}
}
