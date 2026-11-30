package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"sessionforge/internal/go/events"
)

func TestKafkaResultsAreAppliedExactlyOnceAcrossDuplicateDelivery(t *testing.T) {
	if os.Getenv("SESSIONFORGE_KAFKA_INTEGRATION") != "1" {
		t.Skip("set SESSIONFORGE_KAFKA_INTEGRATION=1 to run against Kafka")
	}

	bus, err := events.NewKafkaBus(events.BrokersFromEnv(), 5*time.Second)
	if err != nil {
		t.Fatalf("create Kafka bus: %v", err)
	}
	defer bus.Close()

	store := events.NewMemoryResultStore()
	processor := events.NewProcessor(store, events.NewMemoryDeadLetterQueue())
	consumer := events.NewEventConsumer(processor)
	event := events.TerminalEvent{
		EventID:      fmt.Sprintf("integration-room-%d:terminal:v1", time.Now().UnixNano()),
		EventType:    "dungeon.completed.v1",
		Version:      1,
		PlayerID:     "player-kafka-integration",
		XP:           50,
		RewardPoints: 100,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	consumed := make(chan struct{})
	config := events.DefaultConsumerConfig(nil, fmt.Sprintf("sessionforge-integration-%d", time.Now().UnixNano()))
	config.StartOffset = -2
	config.MaxAttempts = 1
	consumeErr := make(chan error, 1)
	go func() {
		consumeErr <- bus.Consume(ctx, config, func(ctx context.Context, payload []byte) error {
			err := consumer.HandlePayload(ctx, payload)
			if err == nil {
				select {
				case <-consumed:
				default:
					close(consumed)
				}
			}
			return err
		})
	}()

	// The consumer uses a new group and starts from the earliest offset. The
	// short delay lets it join the group before the first publish.
	time.Sleep(500 * time.Millisecond)
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	if err := bus.Publish(ctx, events.DungeonResultsTopic, payload); err != nil {
		t.Fatalf("publish first event: %v", err)
	}
	if err := bus.Publish(ctx, events.DungeonResultsTopic, payload); err != nil {
		t.Fatalf("publish duplicate event: %v", err)
	}

	select {
	case <-consumed:
		cancel()
	case err := <-consumeErr:
		t.Fatalf("consumer stopped before applying event: %v", err)
	case <-ctx.Done():
		t.Fatalf("timed out waiting for Kafka event: %v", ctx.Err())
	}
	if err := <-consumeErr; err != nil {
		t.Fatalf("consumer: %v", err)
	}
	if account := store.Account(event.PlayerID); account.XP != 50 || account.RewardPoints != 100 || account.AppliedEvents != 1 {
		t.Fatalf("account = %+v, want exactly one application", account)
	}
}
