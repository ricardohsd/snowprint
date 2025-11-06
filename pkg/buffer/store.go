package buffer

import (
	"hash/fnv"
)

// Store manages circular buffers for multiple fingerprints using sharding
type Store struct {
	shards    []*Shard
	shardMask uint32
	maxSize   int
}

const defaultShardCount = 256 // Power of 2 for efficient modulo using bitwise AND

// NewStore creates a new sharded request store
func NewStore(maxSize int) *Store {
	shards := make([]*Shard, defaultShardCount)
	for i := 0; i < defaultShardCount; i++ {
		shards[i] = NewShard(maxSize)
	}

	return &Store{
		shards:    shards,
		shardMask: defaultShardCount - 1, // For bitwise AND instead of modulo
		maxSize:   maxSize,
	}
}

// getShard returns the shard for a given fingerprint
func (rs *Store) getShard(fingerprint string) *Shard {
	h := fnv.New32a()
	h.Write([]byte(fingerprint))
	hash := h.Sum32()
	// Use bitwise AND instead of modulo for better performance
	shardIdx := hash & rs.shardMask
	return rs.shards[shardIdx]
}

// Add adds a request to the store
func (rs *Store) Add(req Request) {
	shard := rs.getShard(req.Fingerprint)
	shard.Add(req)
}

// GetHistory returns the history of requests for a fingerprint
func (rs *Store) GetHistory(fingerprint string) []Request {
	shard := rs.getShard(fingerprint)
	return shard.GetHistory(fingerprint)
}
