package kafka

import (
	"os"
	"strings"
)

type Config struct {
	Brokers []string
	Topic   string
}

func LoadConfig() Config {
	brokers := []string{"localhost:9092"}
	if v := strings.TrimSpace(os.Getenv("KAFKA_BROKERS")); v != "" {
		brokers = strings.Split(v, ",")
		for i := range brokers {
			brokers[i] = strings.TrimSpace(brokers[i])
		}
	}

	topic := "time-management.domain-events"
	if v := strings.TrimSpace(os.Getenv("KAFKA_EVENTS_TOPIC")); v != "" {
		topic = v
	}

	return Config{Brokers: brokers, Topic: topic}
}
