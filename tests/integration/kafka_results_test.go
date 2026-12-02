package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"sessionforge/internal/go/events"
)

func TestKafkaResultsAreAppliedExactlyOnceAcrossDuplicateDelivery(t *testing.T) {
	if os.Getenv("SESSIONFORGE_KAFKA_INTEGRATION") != "1" {
		t.Skip("set SESSIONFORGE_KAFKA_INTEGRATION=1 to run against Kafka")
	}

	runID := time.Now().UnixNano()
	bus, err := events.NewKafkaBus(events.BrokersFromEnv(), 5*time.Second)
	if err != nil {
		t.Fatalf("create Kafka bus: %v", err)
	}
	defer bus.Close()

	store := events.NewMemoryResultStore()
	processor := events.NewProcessor(store, events.NewMemoryDeadLetterQueue())
	consumer := events.NewEventConsumer(processor)
	event := events.TerminalEvent{
		EventID:      fmt.Sprintf("integration-room-%d:terminal:v1", runID),
		EventType:    "dungeon.completed.v1",
		Version:      1,
		PlayerID:     fmt.Sprintf("player-kafka-integration-%d", runID),
		XP:           50,
		RewardPoints: 100,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	consumed := make(chan struct{})
	config := events.DefaultConsumerConfig(nil, fmt.Sprintf("sessionforge-integration-%d", runID))
	config.StartOffset = kafka.LastOffset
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

func TestKafkaMalformedResultIsPublishedToDeadLetterTopic(t *testing.T) {
	if os.Getenv("SESSIONFORGE_KAFKA_INTEGRATION") != "1" {
		t.Skip("set SESSIONFORGE_KAFKA_INTEGRATION=1 to run against Kafka")
	}

	bus, err := events.NewKafkaBus(events.BrokersFromEnv(), 5*time.Second)
	if err != nil {
		t.Fatalf("create Kafka bus: %v", err)
	}
	defer bus.Close()

	runID := time.Now().UnixNano()
	groupID := fmt.Sprintf("sessionforge-malformed-%d", runID)
	payload := []byte(fmt.Sprintf(`{"event_id":"malformed-%d"}`, runID))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	config := events.DefaultConsumerConfig(nil, groupID)
	config.StartOffset = kafka.LastOffset
	config.MaxAttempts = 1
	consumeErr := make(chan error, 1)
	go func() {
		consumeErr <- bus.Consume(ctx, config, func(context.Context, []byte) error {
			return events.ErrMalformedEvent
		})
	}()

	dlqConfig := events.DefaultConsumerConfig(nil, fmt.Sprintf("sessionforge-dlq-verifier-%d", runID))
	dlqConfig.Topic = events.DungeonResultsDLQTopic
	dlqConfig.StartOffset = kafka.LastOffset
	dlqConfig.MaxAttempts = 1
	dlqFound := make(chan struct{})
	dlqErr := make(chan error, 1)
	go func() {
		dlqErr <- bus.Consume(ctx, dlqConfig, func(handlerCtx context.Context, candidate []byte) error {
			if string(candidate) == string(payload) {
				close(dlqFound)
				cancel()
			}
			return nil
		})
	}()

	// Start the verifier before publishing so a latest-offset consumer cannot
	// miss the DLQ record while the source consumer is processing the event.
	time.Sleep(500 * time.Millisecond)
	if err := bus.Publish(ctx, events.DungeonResultsTopic, payload); err != nil {
		t.Fatalf("publish malformed event: %v", err)
	}

	select {
	case <-dlqFound:
	case err := <-consumeErr:
		t.Fatalf("source consumer stopped before publishing DLQ: %v", err)
	case <-ctx.Done():
		t.Fatalf("timed out waiting for malformed event in DLQ: %v", ctx.Err())
	}
	if err := <-consumeErr; err != nil {
		t.Fatalf("source consumer: %v", err)
	}
	if err := <-dlqErr; err != nil {
		t.Fatalf("DLQ consumer: %v", err)
	}
}

func TestKafkaConsumerRestartDoesNotReapplyCommittedEvent(t *testing.T) {
	if os.Getenv("SESSIONFORGE_KAFKA_INTEGRATION") != "1" {
		t.Skip("set SESSIONFORGE_KAFKA_INTEGRATION=1 to run against Kafka")
	}

	bus, err := events.NewKafkaBus(events.BrokersFromEnv(), 5*time.Second)
	if err != nil {
		t.Fatalf("create Kafka bus: %v", err)
	}
	defer bus.Close()

	runID := time.Now().UnixNano()
	event := events.TerminalEvent{
		EventID:      fmt.Sprintf("restart-room-%d:terminal:v1", runID),
		EventType:    "dungeon.completed.v1",
		Version:      1,
		PlayerID:     fmt.Sprintf("player-restart-%d", runID),
		XP:           25,
		RewardPoints: 75,
	}
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	groupID := fmt.Sprintf("sessionforge-restart-%d", runID)
	store := events.NewMemoryResultStore()
	processor := events.NewProcessor(store, events.NewMemoryDeadLetterQueue())
	consumer := events.NewEventConsumer(processor)
	config := events.DefaultConsumerConfig(nil, groupID)
	config.StartOffset = kafka.LastOffset
	config.MaxAttempts = 1

	firstCtx, firstCancel := context.WithTimeout(context.Background(), 15*time.Second)
	firstApplied := make(chan struct{})
	firstErr := make(chan error, 1)
	go func() {
		firstErr <- bus.Consume(firstCtx, config, func(ctx context.Context, candidate []byte) error {
			var candidateEvent events.TerminalEvent
			if err := json.Unmarshal(candidate, &candidateEvent); err != nil || candidateEvent.EventID != event.EventID {
				return nil
			}
			if err := consumer.HandlePayload(ctx, candidate); err != nil {
				return err
			}
			close(firstApplied)
			return nil
		})
	}()

	time.Sleep(500 * time.Millisecond)
	if err := bus.Publish(firstCtx, events.DungeonResultsTopic, payload); err != nil {
		firstCancel()
		t.Fatalf("publish restart event: %v", err)
	}
	select {
	case <-firstApplied:
	case err := <-firstErr:
		t.Fatalf("first consumer stopped before applying event: %v", err)
	case <-firstCtx.Done():
		t.Fatalf("timed out waiting for first consumer: %v", firstCtx.Err())
	}
	time.Sleep(500 * time.Millisecond)
	firstCancel()
	if err := <-firstErr; err != nil {
		t.Fatalf("first consumer: %v", err)
	}

	secondCtx, secondCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer secondCancel()
	secondErr := make(chan error, 1)
	go func() {
		secondErr <- bus.Consume(secondCtx, config, func(ctx context.Context, candidate []byte) error {
			var candidateEvent events.TerminalEvent
			if err := json.Unmarshal(candidate, &candidateEvent); err != nil || candidateEvent.EventID != event.EventID {
				return nil
			}
			return consumer.HandlePayload(ctx, candidate)
		})
	}()
	if err := <-secondErr; err != nil {
		t.Fatalf("restarted consumer: %v", err)
	}

	if account := store.Account(event.PlayerID); account.XP != 25 || account.RewardPoints != 75 || account.AppliedEvents != 1 {
		t.Fatalf("account after consumer restart = %+v, want exactly one application", account)
	}
}

func TestKafkaConsumerRetriesAfterTransactionRollback(t *testing.T) {
	if os.Getenv("SESSIONFORGE_KAFKA_INTEGRATION") != "1" {
		t.Skip("set SESSIONFORGE_KAFKA_INTEGRATION=1 to run against Kafka")
	}

	bus, err := events.NewKafkaBus(events.BrokersFromEnv(), 5*time.Second)
	if err != nil {
		t.Fatalf("create Kafka bus: %v", err)
	}
	defer bus.Close()

	runID := time.Now().UnixNano()
	event := events.TerminalEvent{
		EventID:      fmt.Sprintf("rollback-room-%d:terminal:v1", runID),
		EventType:    "dungeon.completed.v1",
		Version:      1,
		PlayerID:     fmt.Sprintf("player-rollback-%d", runID),
		XP:           40,
		RewardPoints: 60,
	}
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}

	store := events.NewMemoryResultStore()
	store.FailNext = true
	processor := events.NewProcessor(store, events.NewMemoryDeadLetterQueue())
	consumer := events.NewEventConsumer(processor)
	config := events.DefaultConsumerConfig(nil, fmt.Sprintf("sessionforge-rollback-%d", runID))
	config.StartOffset = kafka.LastOffset
	config.MaxAttempts = 2
	config.RetryBackoff = 100 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	applied := make(chan struct{})
	consumeErr := make(chan error, 1)
	go func() {
		consumeErr <- bus.Consume(ctx, config, func(handlerCtx context.Context, candidate []byte) error {
			var candidateEvent events.TerminalEvent
			if err := json.Unmarshal(candidate, &candidateEvent); err != nil || candidateEvent.EventID != event.EventID {
				return nil
			}
			if err := consumer.HandlePayload(handlerCtx, candidate); err != nil {
				return err
			}
			close(applied)
			return nil
		})
	}()

	time.Sleep(500 * time.Millisecond)
	if err := bus.Publish(ctx, events.DungeonResultsTopic, payload); err != nil {
		t.Fatalf("publish rollback event: %v", err)
	}
	select {
	case <-applied:
		cancel()
	case err := <-consumeErr:
		t.Fatalf("consumer stopped before retry succeeded: %v", err)
	case <-ctx.Done():
		t.Fatalf("timed out waiting for retry: %v", ctx.Err())
	}
	if err := <-consumeErr; err != nil {
		t.Fatalf("consumer: %v", err)
	}

	if account := store.Account(event.PlayerID); account.XP != 40 || account.RewardPoints != 60 || account.AppliedEvents != 1 {
		t.Fatalf("account after rollback retry = %+v, want one successful application", account)
	}
}

func TestKafkaDeadLetterEventCanBeRecoveredAndReplayed(t *testing.T) {
	if os.Getenv("SESSIONFORGE_KAFKA_INTEGRATION") != "1" {
		t.Skip("set SESSIONFORGE_KAFKA_INTEGRATION=1 to run against Kafka")
	}

	bus, err := events.NewKafkaBus(events.BrokersFromEnv(), 5*time.Second)
	if err != nil {
		t.Fatalf("create Kafka bus: %v", err)
	}
	defer bus.Close()

	runID := time.Now().UnixNano()
	eventID := fmt.Sprintf("recovery-room-%d:terminal:v1", runID)
	playerID := fmt.Sprintf("player-recovery-%d", runID)
	poisonPayload, err := json.Marshal(map[string]string{"event_id": eventID})
	if err != nil {
		t.Fatalf("marshal poison event: %v", err)
	}
	recoveredEvent := events.TerminalEvent{
		EventID:      eventID,
		EventType:    "dungeon.completed.v1",
		Version:      1,
		PlayerID:     playerID,
		XP:           30,
		RewardPoints: 70,
	}
	recoveredPayload, err := json.Marshal(recoveredEvent)
	if err != nil {
		t.Fatalf("marshal recovered event: %v", err)
	}

	store := events.NewMemoryResultStore()
	processor := events.NewProcessor(store, events.NewMemoryDeadLetterQueue())
	consumer := events.NewEventConsumer(processor)
	config := events.DefaultConsumerConfig(nil, fmt.Sprintf("sessionforge-recovery-main-%d", runID))
	config.StartOffset = kafka.LastOffset
	config.MaxAttempts = 1
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	recovered := make(chan struct{})
	applied := make(chan struct{})
	mainErr := make(chan error, 1)
	go func() {
		mainErr <- bus.Consume(ctx, config, func(handlerCtx context.Context, candidate []byte) error {
			var candidateEvent events.TerminalEvent
			if err := json.Unmarshal(candidate, &candidateEvent); err != nil || candidateEvent.EventID != eventID {
				return nil
			}
			if err := consumer.HandlePayload(handlerCtx, candidate); err != nil {
				return err
			}
			close(applied)
			return nil
		})
	}()

	dlqConfig := events.DefaultConsumerConfig(nil, fmt.Sprintf("sessionforge-recovery-dlq-%d", runID))
	dlqConfig.Topic = events.DungeonResultsDLQTopic
	dlqConfig.StartOffset = kafka.LastOffset
	dlqConfig.MaxAttempts = 1
	dlqErr := make(chan error, 1)
	go func() {
		dlqErr <- bus.Consume(ctx, dlqConfig, func(handlerCtx context.Context, candidate []byte) error {
			var poison struct {
				EventID string `json:"event_id"`
			}
			if err := json.Unmarshal(candidate, &poison); err != nil || poison.EventID != eventID {
				return nil
			}
			if err := bus.Publish(handlerCtx, events.DungeonResultsTopic, recoveredPayload); err != nil {
				return err
			}
			close(recovered)
			return nil
		})
	}()

	time.Sleep(500 * time.Millisecond)
	if err := bus.Publish(ctx, events.DungeonResultsTopic, poisonPayload); err != nil {
		t.Fatalf("publish poison event: %v", err)
	}
	select {
	case <-recovered:
	case err := <-mainErr:
		t.Fatalf("main consumer stopped before DLQ recovery: %v", err)
	case <-ctx.Done():
		t.Fatalf("timed out waiting for DLQ recovery: %v", ctx.Err())
	}
	select {
	case <-applied:
		cancel()
	case err := <-mainErr:
		t.Fatalf("main consumer stopped before replay apply: %v", err)
	case <-ctx.Done():
		t.Fatalf("timed out waiting for replay apply: %v", ctx.Err())
	}
	if err := <-mainErr; err != nil {
		t.Fatalf("main consumer: %v", err)
	}
	if err := <-dlqErr; err != nil {
		t.Fatalf("DLQ consumer: %v", err)
	}

	if account := store.Account(playerID); account.XP != 30 || account.RewardPoints != 70 || account.AppliedEvents != 1 {
		t.Fatalf("account after DLQ recovery = %+v, want one application", account)
	}
}
