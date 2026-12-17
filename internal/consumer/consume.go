package reading_consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/segmentio/kafka-go"
)

func (c *Consumer) Consume(ctx context.Context) error {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: c.brokers, Topic: c.topic, GroupID: c.groupID,
		MinBytes: 1, MaxBytes: 10e6,
		WatchPartitionChanges: true, PartitionWatchInterval: 5 * time.Second,
	})
	defer reader.Close()
	for {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			slog.Error("не удалось получить событие показания из Kafka", "ошибка", err)
			continue
		}
		var event models.ReadingEvent
		if err := json.Unmarshal(message.Value, &event); err != nil {
			slog.Error("не удалось разобрать событие показания из Kafka", "ошибка", err)
			if commitErr := reader.CommitMessages(ctx, message); commitErr != nil {
				slog.Error("не удалось подтвердить пропуск некорректного события Kafka", "ошибка", commitErr)
			}
			continue
		}
		for {
			if err := c.processor.Handle(ctx, event); err == nil {
				break
			} else {
				slog.Error("не удалось обработать событие Kafka, повторная попытка", "ошибка", err, "идентификатор_счётчика", event.MeterID)
			}
			timer := time.NewTimer(3 * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil
			case <-timer.C:
			}
		}
		if err := reader.CommitMessages(ctx, message); err != nil {
			slog.Error("не удалось подтвердить обработку события Kafka", "ошибка", err)
		}
	}
}
