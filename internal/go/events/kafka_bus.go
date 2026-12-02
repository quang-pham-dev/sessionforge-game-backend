package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
	"sessionforge/internal/go/observability"
)

type KafkaDeadLetterQueue struct {
	bus   *KafkaBus
	topic string
}

func NewKafkaDeadLetterQueue(bus *KafkaBus, topic string) *KafkaDeadLetterQueue {
	if topic == "" {
		topic = DungeonResultsDLQTopic
	}
	return &KafkaDeadLetterQueue{bus: bus, topic: topic}
}

func (q *KafkaDeadLetterQueue) Publish(ctx context.Context, event TerminalEvent, reason error) error {
	payload, err := json.Marshal(struct {
		Event  TerminalEvent `json:"event"`
		Reason string        `json:"reason"`
	}{Event: event, Reason: reason.Error()})
	if err != nil {
		return err
	}
	return q.bus.Publish(ctx, q.topic, payload)
}

type KafkaBus struct {
	brokers      []string
	writeTimeout time.Duration
	mu           sync.Mutex
	writers      map[string]*kafka.Writer
	metrics      *observability.Metrics
}

func NewKafkaBus(brokers []string, writeTimeout time.Duration) (*KafkaBus, error) {
	if len(brokers) == 0 {
		return nil, errors.New("at least one Kafka broker is required")
	}
	if writeTimeout <= 0 {
		writeTimeout = 10 * time.Second
	}
	return &KafkaBus{
		brokers:      append([]string(nil), brokers...),
		writeTimeout: writeTimeout,
		writers:      make(map[string]*kafka.Writer),
		metrics:      observability.NewMetrics(),
	}, nil
}

func (b *KafkaBus) Metrics() *observability.Metrics { return b.metrics }

func (b *KafkaBus) Publish(ctx context.Context, topic string, payload []byte) error {
	if topic == "" {
		return errors.New("Kafka topic is required")
	}
	writer := b.writer(topic)
	writeCtx, cancel := context.WithTimeout(ctx, b.writeTimeout)
	defer cancel()
	if err := writer.WriteMessages(writeCtx, kafka.Message{Value: append([]byte(nil), payload...)}); err != nil {
		b.metrics.IncDependencyErrors()
		return err
	}
	return nil
}

func (b *KafkaBus) Consume(ctx context.Context, config ConsumerConfig, handler func(context.Context, []byte) error) error {
	if config.Topic == "" || config.GroupID == "" {
		return errors.New("Kafka topic and consumer group are required")
	}
	if len(config.Brokers) == 0 {
		config.Brokers = append([]string(nil), b.brokers...)
	}
	if config.MaxAttempts < 1 {
		config.MaxAttempts = 1
	}
	if config.ReadTimeout <= 0 {
		config.ReadTimeout = 10 * time.Second
	}
	if config.RetryBackoff < 0 {
		config.RetryBackoff = 0
	}
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        config.Brokers,
		GroupID:        config.GroupID,
		Topic:          config.Topic,
		StartOffset:    config.StartOffset,
		MaxBytes:       10e6,
		MinBytes:       1,
		MaxWait:        config.ReadTimeout,
		CommitInterval: 0,
	})
	defer reader.Close()

	for {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, io.EOF) {
				return nil
			}
			b.metrics.IncDependencyErrors()
			return fmt.Errorf("fetch Kafka message: %w", err)
		}
		if !message.Time.IsZero() && time.Since(message.Time) > 0 {
			b.metrics.ObserveEventLag(time.Since(message.Time))
		}

		if err := b.handleMessage(ctx, config, message, handler); err != nil {
			b.metrics.IncDependencyErrors()
			return err
		}
		if err := reader.CommitMessages(ctx, message); err != nil {
			if errors.Is(ctx.Err(), context.Canceled) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return nil
			}
			b.metrics.IncDependencyErrors()
			return fmt.Errorf("commit Kafka message: %w", err)
		}
	}
}

func (b *KafkaBus) handleMessage(ctx context.Context, config ConsumerConfig, message kafka.Message, handler func(context.Context, []byte) error) error {
	var lastErr error
	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		if err := handler(ctx, message.Value); err == nil {
			return nil
		} else {
			lastErr = err
			if errors.Is(err, ErrMalformedEvent) {
				break
			}
			if attempt < config.MaxAttempts && config.RetryBackoff > 0 {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(config.RetryBackoff):
				}
			}
		}
	}

	deadLetterTopic := config.DeadLetter
	if deadLetterTopic == "" {
		deadLetterTopic = DungeonResultsDLQTopic
	}
	if err := b.publishWithMetadata(ctx, deadLetterTopic, message, lastErr); err != nil {
		b.metrics.IncDependencyErrors()
		return fmt.Errorf("publish Kafka dead letter: %w (original error: %v)", err, lastErr)
	}
	return nil
}

func (b *KafkaBus) publishWithMetadata(ctx context.Context, topic string, message kafka.Message, cause error) error {
	writer := b.writer(topic)
	writeCtx, cancel := context.WithTimeout(ctx, b.writeTimeout)
	defer cancel()
	return writer.WriteMessages(writeCtx, kafka.Message{
		Key:   append([]byte(nil), message.Key...),
		Value: append([]byte(nil), message.Value...),
		Headers: []kafka.Header{{
			Key:   "x-sessionforge-error",
			Value: []byte(cause.Error()),
		}},
	})
}

func (b *KafkaBus) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	var joined error
	for topic, writer := range b.writers {
		if err := writer.Close(); err != nil {
			joined = errors.Join(joined, fmt.Errorf("close Kafka writer %s: %w", topic, err))
		}
	}
	b.writers = make(map[string]*kafka.Writer)
	return joined
}

func (b *KafkaBus) writer(topic string) *kafka.Writer {
	b.mu.Lock()
	defer b.mu.Unlock()
	if writer, ok := b.writers[topic]; ok {
		return writer
	}
	writer := &kafka.Writer{
		Addr:         kafka.TCP(b.brokers...),
		Topic:        topic,
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		WriteTimeout: b.writeTimeout,
		ReadTimeout:  b.writeTimeout,
	}
	b.writers[topic] = writer
	return writer
}
