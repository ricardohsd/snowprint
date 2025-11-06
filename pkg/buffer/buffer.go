package buffer

import (
	"sync"
	"time"
)

// Request represents a single request entry
type Request struct {
	Fingerprint string    `json:"fingerprint"`
	Path        string    `json:"path"`
	Timestamp   time.Time `json:"ts"`
}

// CircularBuffer represents a circular buffer for storing requests
type CircularBuffer struct {
	buffer  []Request
	head    int
	size    int
	maxSize int
	mu      sync.RWMutex
}

// NewCircularBuffer creates a new circular buffer with the specified size
func NewCircularBuffer(maxSize int) *CircularBuffer {
	return &CircularBuffer{
		buffer:  make([]Request, maxSize),
		head:    0,
		size:    0,
		maxSize: maxSize,
	}
}

// Add adds a request to the circular buffer
func (cb *CircularBuffer) Add(req Request) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.buffer[cb.head] = req
	cb.head = (cb.head + 1) % cb.maxSize

	if cb.size < cb.maxSize {
		cb.size++
	}
}

// GetAll returns all requests in chronological order (oldest first)
func (cb *CircularBuffer) GetAll() []Request {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	if cb.size == 0 {
		return []Request{}
	}

	result := make([]Request, cb.size)

	// If buffer is not full, start from index 0
	if cb.size < cb.maxSize {
		copy(result, cb.buffer[:cb.size])
		return result
	}

	// If buffer is full, start from head (oldest element)
	for i := 0; i < cb.size; i++ {
		idx := (cb.head + i) % cb.maxSize
		result[i] = cb.buffer[idx]
	}

	return result
}

// Shard represents a single shard of the store
type Shard struct {
	buffers map[string]*CircularBuffer
	maxSize int
	mu      sync.RWMutex
}

// NewShard creates a new shard
func NewShard(maxSize int) *Shard {
	return &Shard{
		buffers: make(map[string]*CircularBuffer),
		maxSize: maxSize,
	}
}

// Add adds a request to the shard
func (s *Shard) Add(req Request) {
	s.mu.Lock()
	buffer, exists := s.buffers[req.Fingerprint]
	if !exists {
		buffer = NewCircularBuffer(s.maxSize)
		s.buffers[req.Fingerprint] = buffer
	}
	s.mu.Unlock()

	buffer.Add(req)
}

// GetHistory returns the history of requests for a fingerprint
func (s *Shard) GetHistory(fingerprint string) []Request {
	s.mu.RLock()
	buffer, exists := s.buffers[fingerprint]
	s.mu.RUnlock()

	if !exists {
		return []Request{}
	}

	return buffer.GetAll()
}
