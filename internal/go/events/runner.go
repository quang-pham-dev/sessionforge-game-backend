package events

import (
	"context"
	"database/sql"

	"fmt"
)

func RunResultConsumer(ctx context.Context, db *sql.DB, bus *KafkaBus, groupID string) error {
	if db == nil {
		return fmt.Errorf("result consumer database is required")
	}
	if bus == nil {
		return fmt.Errorf("result consumer Kafka bus is required")
	}
	if groupID == "" {
		groupID = ResultConsumerGroup
	}
	processor := NewProcessor(
		NewPostgresResultStore(db),
		NewKafkaDeadLetterQueue(bus, DungeonResultsDLQTopic),
	)
	config := DefaultConsumerConfig(nil, groupID)
	config.MaxAttempts = MaxAttemptsFromEnv(config.MaxAttempts)
	return bus.Consume(ctx, config, NewEventConsumer(processor).HandlePayload)
}
