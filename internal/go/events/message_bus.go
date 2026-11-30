package events

import (
	"context"
	"encoding/json"
)

type MessageBus interface {
	Publish(ctx context.Context, topic string, payload []byte) error
	Consume(ctx context.Context, topic string, handler func(context.Context, []byte) error) error
}

type EventPublisher struct {
	bus   MessageBus
	topic string
}

func NewEventPublisher(bus MessageBus, topic string) *EventPublisher {
	return &EventPublisher{bus: bus, topic: topic}
}

func (p *EventPublisher) Publish(ctx context.Context, event TerminalEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return p.bus.Publish(ctx, p.topic, payload)
}

type EventConsumer struct{ processor *Processor }

func NewEventConsumer(processor *Processor) *EventConsumer {
	return &EventConsumer{processor: processor}
}

func (c *EventConsumer) HandlePayload(ctx context.Context, payload []byte) error {
	var event TerminalEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return c.processor.Handle(ctx, TerminalEvent{})
	}
	return c.processor.Handle(ctx, event)
}
