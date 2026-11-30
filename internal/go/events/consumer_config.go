package events

import (
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	DungeonResultsTopic      = "sessionforge.dungeon-results.v1"
	DungeonResultsRetryTopic = "sessionforge.dungeon-results.v1.retry"
	DungeonResultsDLQTopic   = "sessionforge.dungeon-results.v1.dlq"
	ProgressionConsumerGroup = "sessionforge-progression-v1"
	EconomyConsumerGroup     = "sessionforge-economy-v1"
	ResultConsumerGroup      = "sessionforge-results-v1"
)

type ConsumerConfig struct {
	Brokers      []string
	Topic        string
	GroupID      string
	RetryTopic   string
	DeadLetter   string
	MaxAttempts  int
	StartOffset  int64
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	RetryBackoff time.Duration
}

func DefaultConsumerConfig(brokers []string, groupID string) ConsumerConfig {
	return ConsumerConfig{
		Brokers:      append([]string(nil), brokers...),
		Topic:        DungeonResultsTopic,
		GroupID:      groupID,
		RetryTopic:   DungeonResultsRetryTopic,
		DeadLetter:   DungeonResultsDLQTopic,
		MaxAttempts:  3,
		StartOffset:  -1,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		RetryBackoff: 100 * time.Millisecond,
	}
}

func BrokersFromEnv() []string {
	value := os.Getenv("KAFKA_BROKERS")
	if value == "" {
		value = "localhost:9092"
	}
	brokers := make([]string, 0, 2)
	for _, broker := range strings.Split(value, ",") {
		if broker = strings.TrimSpace(broker); broker != "" {
			brokers = append(brokers, broker)
		}
	}
	return brokers
}

func MaxAttemptsFromEnv(fallback int) int {
	value, err := strconv.Atoi(os.Getenv("KAFKA_MAX_ATTEMPTS"))
	if err != nil || value < 1 {
		return fallback
	}
	return value
}
