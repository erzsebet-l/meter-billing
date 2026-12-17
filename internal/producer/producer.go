package reading_producer

import "github.com/segmentio/kafka-go"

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

func (p *Producer) Close() error { return p.writer.Close() }
