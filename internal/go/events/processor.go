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
	EventID      string         `json:"event_id"`
	EventType    string         `json:"event_type"`
	Version      int            `json:"version"`
	RoomID       string         `json:"room_id,omitempty"`
	PlayerID     string         `json:"player_id"`
	PlayerIDs    []string       `json:"player_ids,omitempty"`
	XP           int64          `json:"xp"`
	RewardPoints int64          `json:"reward_points"`
	Rewards      []PlayerReward `json:"rewards,omitempty"`
}

type PlayerReward struct {
	PlayerID     string `json:"player_id"`
	XP           int64  `json:"xp"`
	RewardPoints int64  `json:"reward_points"`
}

func (e TerminalEvent) Validate() error {
	if e.EventID == "" || e.Version != 1 {
		return ErrMalformedEvent
	}
	if e.EventType != "dungeon.completed.v1" && e.EventType != "dungeon.failed.v1" {
		return ErrMalformedEvent
	}
	if e.XP < 0 || e.RewardPoints < 0 {
		return ErrMalformedEvent
	}
	rewards, err := e.rewardsForPlayers()
	if err != nil {
		return err
	}
	for _, reward := range rewards {
		if reward.PlayerID == "" || reward.XP < 0 || reward.RewardPoints < 0 {
			return ErrMalformedEvent
		}
	}
	return nil
}

func (e TerminalEvent) rewardsForPlayers() ([]PlayerReward, error) {
	if len(e.Rewards) > 0 {
		return append([]PlayerReward(nil), e.Rewards...), nil
	}
	if e.PlayerID != "" {
		return []PlayerReward{{PlayerID: e.PlayerID, XP: e.XP, RewardPoints: e.RewardPoints}}, nil
	}
	if len(e.PlayerIDs) == 0 {
		return nil, ErrMalformedEvent
	}
	rewards := make([]PlayerReward, 0, len(e.PlayerIDs))
	for _, playerID := range e.PlayerIDs {
		rewards = append(rewards, PlayerReward{PlayerID: playerID, XP: e.XP, RewardPoints: e.RewardPoints})
	}
	return rewards, nil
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
	rewards, err := event.rewardsForPlayers()
	if err != nil {
		return err
	}
	for _, reward := range rewards {
		account := s.accounts[reward.PlayerID]
		account.XP += reward.XP
		account.RewardPoints += reward.RewardPoints
		account.AppliedEvents++
		s.accounts[reward.PlayerID] = account
	}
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
