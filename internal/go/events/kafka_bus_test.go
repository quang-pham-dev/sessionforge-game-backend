package events

import (
	"testing"
	"time"
)

func TestDefaultConsumerConfigUsesExplicitDeliveryPolicy(t *testing.T) {
	config := DefaultConsumerConfig([]string{"kafka:29092"}, ProgressionConsumerGroup)
	if config.Topic != DungeonResultsTopic {
		t.Fatalf("topic = %q, want %q", config.Topic, DungeonResultsTopic)
	}
	if config.RetryTopic != DungeonResultsRetryTopic || config.DeadLetter != DungeonResultsDLQTopic {
		t.Fatalf("retry/dead-letter topics = %q/%q", config.RetryTopic, config.DeadLetter)
	}
	if config.GroupID != ProgressionConsumerGroup || config.MaxAttempts != 3 {
		t.Fatalf("consumer policy = %+v", config)
	}
	if config.StartOffset != -1 || config.ReadTimeout <= 0 || config.WriteTimeout <= 0 || config.RetryBackoff != 100*time.Millisecond {
		t.Fatalf("delivery policy = %+v", config)
	}
}

func TestKafkaBusRequiresBroker(t *testing.T) {
	if _, err := NewKafkaBus(nil, time.Second); err == nil {
		t.Fatal("expected missing broker error")
	}
}
