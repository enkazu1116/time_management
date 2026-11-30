package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"time_management/backend/internal/domain/shared/events"

	"github.com/segmentio/kafka-go"
)

// Store は Kafka topic をイベントストアとして使う。
type Store struct {
	writer *kafka.Writer
	cfg    Config
}

func NewStore(cfg Config) *Store {
	return &Store{
		cfg: cfg,
		writer: &kafka.Writer{
			Addr:         kafka.TCP(cfg.Brokers...),
			Topic:        cfg.Topic,
			Balancer:     &kafka.Hash{},
			RequiredAcks: kafka.RequireOne,
		},
	}
}

func (s *Store) Append(ctx context.Context, envs ...events.Envelope) error {
	if len(envs) == 0 {
		return nil
	}

	msgs := make([]kafka.Message, 0, len(envs))
	for _, env := range envs {
		body, err := json.Marshal(env)
		if err != nil {
			return fmt.Errorf("kafka eventstore: marshal: %w", err)
		}
		msgs = append(msgs, kafka.Message{
			Key:   []byte(env.AggregateType + ":" + env.AggregateID.String()),
			Value: body,
			Time:  env.OccurredAt,
		})
	}

	if err := s.writer.WriteMessages(ctx, msgs...); err != nil {
		return fmt.Errorf("kafka eventstore: append: %w", err)
	}
	return nil
}

func (s *Store) Subscribe(ctx context.Context, groupID string, handler events.Handler) error {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     s.cfg.Brokers,
		Topic:       s.cfg.Topic,
		GroupID:     groupID,
		StartOffset: kafka.FirstOffset,
		MinBytes:    1,
		MaxBytes:    10e6,
		MaxWait:     time.Second,
	})
	defer reader.Close()

	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			return err
		}

		var env events.Envelope
		if err := json.Unmarshal(msg.Value, &env); err != nil {
			return fmt.Errorf("kafka eventstore: unmarshal: %w", err)
		}
		if err := handler(ctx, env); err != nil {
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
