package events

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrMalformedEvent    = errors.New("malformed terminal event")
	ErrTransactionFailed = errors.New("result transaction failed")
)

type TerminalEvent struct {
	EventID      string `json:"event_id"`
	EventType    string `json:"event_type"`
	Version      int    `json:"version"`
	PlayerID     string `json:"player_id"`
	XP           int64  `json:"xp"`
	RewardPoints int64  `json:"reward_points"`
}

func (e TerminalEvent) Validate() error {
	if e.EventID == "" || e.PlayerID == "" || e.Version != 1 {
		return ErrMalformedEvent
	}
	if e.EventType != "dungeon.completed.v1" && e.EventType != "dungeon.failed.v1" {
		return ErrMalformedEvent
	}
	if e.XP < 0 || e.RewardPoints < 0 {
		return ErrMalformedEvent
	}
	return nil
}

type Account struct {
	XP            int64
	RewardPoints  int64
	AppliedEvents int
}

type ResultStore interface {
	Apply(ctx context.Context, event TerminalEvent) error
}
type DeadLetterQueue interface {
	Publish(ctx context.Context, event TerminalEvent, reason error) error
}

type Processor struct {
	store       ResultStore
	deadLetters DeadLetterQueue
}

func NewProcessor(store ResultStore, deadLetters DeadLetterQueue) *Processor {
	return &Processor{store: store, deadLetters: deadLetters}
}

func (p *Processor) Handle(ctx context.Context, event TerminalEvent) error {
	if err := event.Validate(); err != nil {
		_ = p.deadLetters.Publish(ctx, event, err)
		return err
	}
	return p.store.Apply(ctx, event)
}

func (p *Processor) HandleWithRetry(ctx context.Context, event TerminalEvent, attempts int) error {
	if attempts < 1 {
		attempts = 1
	}
	var err error
	for i := 0; i < attempts; i++ {
		if err = p.Handle(ctx, event); err == nil {
			return nil
		}
		if errors.Is(err, ErrMalformedEvent) {
			return err
		}
	}
	_ = p.deadLetters.Publish(ctx, event, err)
	return err
}

type memoryResultStore struct {
	mu        sync.Mutex
	accounts  map[string]Account
	processed map[string]struct{}
	FailNext  bool
}

func NewMemoryResultStore() *memoryResultStore {
	return &memoryResultStore{accounts: map[string]Account{}, processed: map[string]struct{}{}}
}

func (s *memoryResultStore) Apply(_ context.Context, event TerminalEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.FailNext {
		s.FailNext = false
		return ErrTransactionFailed
	}
	if _, exists := s.processed[event.EventID]; exists {
		return nil
	}
	account := s.accounts[event.PlayerID]
	account.XP += event.XP
	account.RewardPoints += event.RewardPoints
	account.AppliedEvents++
	s.accounts[event.PlayerID] = account
	s.processed[event.EventID] = struct{}{}
	return nil
}

func (s *memoryResultStore) Account(playerID string) Account {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.accounts[playerID]
}

type memoryDeadLetterQueue struct {
	mu     sync.Mutex
	events []TerminalEvent
}

func NewMemoryDeadLetterQueue() *memoryDeadLetterQueue { return &memoryDeadLetterQueue{} }
func (q *memoryDeadLetterQueue) Publish(_ context.Context, event TerminalEvent, _ error) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.events = append(q.events, event)
	return nil
}
func (q *memoryDeadLetterQueue) Events() []TerminalEvent {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]TerminalEvent(nil), q.events...)
}
