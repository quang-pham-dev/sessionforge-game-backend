package events

import (
	"context"
	"errors"
	"testing"
)

func completedEvent() TerminalEvent {
	return TerminalEvent{EventID: "event-1", EventType: "dungeon.completed.v1", PlayerID: "player-1", XP: 25, RewardPoints: 100, Version: 1}
}

func TestProcessorAppliesDuplicateDeliveryExactlyOnce(t *testing.T) {
	store := NewMemoryResultStore()
	processor := NewProcessor(store, NewMemoryDeadLetterQueue())

	if err := processor.Handle(context.Background(), completedEvent()); err != nil {
		t.Fatalf("first delivery: %v", err)
	}
	if err := processor.Handle(context.Background(), completedEvent()); err != nil {
		t.Fatalf("duplicate delivery: %v", err)
	}
	account := store.Account("player-1")
	if account.XP != 25 || account.RewardPoints != 100 || account.AppliedEvents != 1 {
		t.Fatalf("account = %+v, want one application", account)
	}
}

func TestProcessorAppliesRoomRewardsToEachPlayerExactlyOnce(t *testing.T) {
	store := NewMemoryResultStore()
	processor := NewProcessor(store, NewMemoryDeadLetterQueue())
	event := TerminalEvent{
		EventID:   "room-1:terminal:v1",
		EventType: "dungeon.completed.v1",
		Version:   1,
		RoomID:    "room-1",
		Rewards: []PlayerReward{
			{PlayerID: "player-1", XP: 25, RewardPoints: 100},
			{PlayerID: "player-2", XP: 25, RewardPoints: 100},
		},
	}

	if err := processor.Handle(context.Background(), event); err != nil {
		t.Fatalf("first delivery: %v", err)
	}
	if err := processor.Handle(context.Background(), event); err != nil {
		t.Fatalf("duplicate delivery: %v", err)
	}
	for _, playerID := range []string{"player-1", "player-2"} {
		if account := store.Account(playerID); account.XP != 25 || account.RewardPoints != 100 || account.AppliedEvents != 1 {
			t.Fatalf("account[%s] = %+v, want one application", playerID, account)
		}
	}
}

func TestProcessorRestartSemanticsUsePersistedProcessedEventIDs(t *testing.T) {
	store := NewMemoryResultStore()
	first := NewProcessor(store, NewMemoryDeadLetterQueue())
	if err := first.Handle(context.Background(), completedEvent()); err != nil {
		t.Fatalf("first processor: %v", err)
	}
	second := NewProcessor(store, NewMemoryDeadLetterQueue())
	if err := second.Handle(context.Background(), completedEvent()); err != nil {
		t.Fatalf("restarted processor: %v", err)
	}
	if got := store.Account("player-1").AppliedEvents; got != 1 {
		t.Fatalf("applied events = %d, want 1", got)
	}
}

func TestProcessorRollsBackFailedTransaction(t *testing.T) {
	store := NewMemoryResultStore()
	store.FailNext = true
	processor := NewProcessor(store, NewMemoryDeadLetterQueue())
	if err := processor.Handle(context.Background(), completedEvent()); !errors.Is(err, ErrTransactionFailed) {
		t.Fatalf("error = %v, want %v", err, ErrTransactionFailed)
	}
	if account := store.Account("player-1"); account.XP != 0 || account.AppliedEvents != 0 {
		t.Fatalf("rollback account = %+v", account)
	}
	if err := processor.Handle(context.Background(), completedEvent()); err != nil {
		t.Fatalf("retry after rollback: %v", err)
	}
}

func TestProcessorDeadLettersMalformedPayloadAfterRetryBudget(t *testing.T) {
	dlq := NewMemoryDeadLetterQueue()
	processor := NewProcessor(NewMemoryResultStore(), dlq)
	invalid := TerminalEvent{EventID: "", Version: 1, PlayerID: "player-1"}
	if err := processor.Handle(context.Background(), invalid); !errors.Is(err, ErrMalformedEvent) {
		t.Fatalf("error = %v, want %v", err, ErrMalformedEvent)
	}
	if len(dlq.Events()) != 1 {
		t.Fatalf("dead letter count = %d, want 1", len(dlq.Events()))
	}
}
