package buffer

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// BenchmarkStore_ParallelAdd benchmarks parallel adds to the sharded store
func BenchmarkStore_ParallelAdd(b *testing.B) {
	store := NewStore(100)

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			req := Request{
				Fingerprint: fmt.Sprintf("user%d", i%1000), // 1000 unique fingerprints
				Path:        "/test",
				Timestamp:   time.Now(),
			}
			store.Add(req)
			i++
		}
	})
}

// BenchmarkStore_ParallelReadWrite benchmarks mixed read/write workload
func BenchmarkStore_ParallelReadWrite(b *testing.B) {
	store := NewStore(100)

	// Pre-populate with some data
	for i := 0; i < 100; i++ {
		for j := 0; j < 10; j++ {
			store.Add(Request{
				Fingerprint: fmt.Sprintf("user%d", i),
				Path:        fmt.Sprintf("/path%d", j),
				Timestamp:   time.Now(),
			})
		}
	}

	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			if i%2 == 0 {
				// Write
				req := Request{
					Fingerprint: fmt.Sprintf("user%d", i%1000),
					Path:        "/test",
					Timestamp:   time.Now(),
				}
				store.Add(req)
			} else {
				// Read
				store.GetHistory(fmt.Sprintf("user%d", i%1000))
			}
			i++
		}
	})
}

// BenchmarkStore_HighContention benchmarks high contention scenario (few fingerprints)
func BenchmarkStore_HighContention(b *testing.B) {
	store := NewStore(100)

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			req := Request{
				Fingerprint: fmt.Sprintf("user%d", i%10), // Only 10 fingerprints = high contention
				Path:        "/test",
				Timestamp:   time.Now(),
			}
			store.Add(req)
			i++
		}
	})
}

// BenchmarkStore_LowContention benchmarks low contention scenario (many fingerprints)
func BenchmarkStore_LowContention(b *testing.B) {
	store := NewStore(100)

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			req := Request{
				Fingerprint: fmt.Sprintf("user%d", i%10000), // 10k fingerprints = low contention
				Path:        "/test",
				Timestamp:   time.Now(),
			}
			store.Add(req)
			i++
		}
	})
}

// BenchmarkCircularBuffer_Add benchmarks single circular buffer adds
func BenchmarkCircularBuffer_Add(b *testing.B) {
	buffer := NewCircularBuffer(100)

	for i := 0; i < b.N; i++ {
		req := Request{
			Fingerprint: "user1",
			Path:        "/test",
			Timestamp:   time.Now(),
		}
		buffer.Add(req)
	}
}

// BenchmarkCircularBuffer_GetAll benchmarks getting all items from buffer
func BenchmarkCircularBuffer_GetAll(b *testing.B) {
	buffer := NewCircularBuffer(100)

	// Pre-populate
	for i := 0; i < 100; i++ {
		buffer.Add(Request{
			Fingerprint: "user1",
			Path:        fmt.Sprintf("/path%d", i),
			Timestamp:   time.Now(),
		})
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		buffer.GetAll()
	}
}

// BenchmarkShardDistribution tests shard distribution quality
func BenchmarkShardDistribution(b *testing.B) {
	store := NewStore(100)

	// Measure distribution across shards
	b.Run("Distribution", func(b *testing.B) {
		distribution := make(map[uint32]int)
		var mu sync.Mutex

		for i := 0; i < 10000; i++ {
			fingerprint := fmt.Sprintf("user%d", i)
			h := store.getShard(fingerprint)

			// Count which shard this fingerprint maps to
			mu.Lock()
			shardIdx := 0
			for idx, shard := range store.shards {
				if shard == h {
					shardIdx = idx
					break
				}
			}
			distribution[uint32(shardIdx)]++
			mu.Unlock()
		}

		b.ReportMetric(float64(len(distribution)), "shards_used")

		// Calculate standard deviation to check uniformity
		mean := float64(10000) / float64(len(distribution))
		variance := 0.0
		for _, count := range distribution {
			diff := float64(count) - mean
			variance += diff * diff
		}
		variance /= float64(len(distribution))
		stddev := variance
		if stddev > 0 {
			stddev = float64(int(variance * 100)) / 100 // Simple sqrt approximation
		}

		b.ReportMetric(stddev, "distribution_stddev")
	})
}
