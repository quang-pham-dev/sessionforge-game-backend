package economy

// RewardPoints are applied by the events ResultStore transaction. This package
// owns the vocabulary used by economy-facing queries and commands.
type Wallet struct {
	PlayerID     string
	RewardPoints int64
}
