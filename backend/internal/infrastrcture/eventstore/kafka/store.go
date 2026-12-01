package kafka

import (
	"context"
	"fmt"
	"time"

	"time_management/backend/internal/domain/shared/events"

	"github.com/segmentio/kafka-go"
)

// Store は Kafka topic をイベントストアとして使う（Polling 購読）。
type Store struct {
	writer  *kafka.Writer
	brokers []string
	topic   string
	groupID string
}

func NewStore(brokers []string, topic, groupID string) *Store {
	return &Store{
		brokers: brokers,
		topic:   topic,
		groupID: groupID,
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        topic,
			RequiredAcks: kafka.RequireOne,
		},
	}
}

func (s *Store) Append(ctx context.Context, payload []byte) error {
	if err := s.writer.WriteMessages(ctx, kafka.Message{Value: payload}); err != nil {
		return fmt.Errorf("kafka eventstore: append: %w", err)
	}
	return nil
}

func (s *Store) Subscribe(ctx context.Context, handler events.Handler) error {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     s.brokers,
		Topic:       s.topic,
		GroupID:     s.groupID,
		StartOffset: kafka.FirstOffset,
		MinBytes:    1,
		MaxBytes:    10e6,
		MaxWait:     time.Second, // Polling 間隔の上限
	})
	defer reader.Close()

	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			return err
		}
		if err := handler(ctx, msg.Value); err != nil {
			return err
		}
		if err := reader.CommitMessages(ctx, msg); err != nil {
			return fmt.Errorf("kafka eventstore: commit: %w", err)
		}
	}
}

func (s *Store) Close() error {
	if s.writer == nil {
		return nil
	}
	return s.writer.Close()
}
