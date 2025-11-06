package validator

import (
	"fmt"
	"snowprint/pkg/buffer"
	"snowprint/pkg/config"
	"testing"
	"time"
)

// BenchmarkValidate_EmptyHistory benchmarks validation with no history
func BenchmarkValidate_EmptyHistory(b *testing.B) {
	store := buffer.NewStore(100)
	cfg := &config.Config{
		ValidPath:        []string{"/a", "/b", "/c", "/d"},
		Interval:         "5s",
		AnomalyThreshold: 1.0,
		Weights: config.Weights{
			OutOfOrder:      1.0,
			OutOfTimeWindow: 0.3,
			MissingPath:     0.5,
		},
	}
	v := New(cfg, store)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		req := buffer.Request{
			Fingerprint: "user1",
			Path:        "/a",
			Timestamp:   time.Now(),
		}
		v.Validate(req)
	}
}

// BenchmarkValidate_WithHistory benchmarks validation with existing history
func BenchmarkValidate_WithHistory(b *testing.B) {
	store := buffer.NewStore(100)
	cfg := &config.Config{
		ValidPath:        []string{"/a", "/b", "/c", "/d"},
		Interval:         "5s",
		AnomalyThreshold: 1.0,
		Weights: config.Weights{
			OutOfOrder:      1.0,
			OutOfTimeWindow: 0.3,
			MissingPath:     0.5,
		},
	}
	v := New(cfg, store)

	// Pre-populate with history
	baseTime := time.Now()
	for i := 0; i < 50; i++ {
		store.Add(buffer.Request{
			Fingerprint: "user1",
			Path:        "/a",
			Timestamp:   baseTime.Add(time.Duration(i) * time.Millisecond),
		})
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		req := buffer.Request{
			Fingerprint: "user1",
			Path:        "/b",
			Timestamp:   time.Now(),
		}
		v.Validate(req)
	}
}

// BenchmarkValidate_ParallelMultipleFingerprints benchmarks parallel validation with different fingerprints
func BenchmarkValidate_ParallelMultipleFingerprints(b *testing.B) {
	store := buffer.NewStore(100)
	cfg := &config.Config{
		ValidPath:        []string{"/a", "/b", "/c", "/d"},
		Interval:         "5s",
		AnomalyThreshold: 1.0,
		Weights: config.Weights{
			OutOfOrder:      1.0,
			OutOfTimeWindow: 0.3,
			MissingPath:     0.5,
		},
	}
	v := New(cfg, store)

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			req := buffer.Request{
				Fingerprint: fmt.Sprintf("user%d", i%1000),
				Path:        "/a",
				Timestamp:   time.Now(),
			}
			v.Validate(req)
			i++
		}
	})
}

// BenchmarkCalculateScore benchmarks score calculation
func BenchmarkCalculateScore(b *testing.B) {
	store := buffer.NewStore(100)
	cfg := &config.Config{
		ValidPath:        []string{"/a", "/b", "/c", "/d"},
		Interval:         "5s",
		AnomalyThreshold: 1.0,
		Weights: config.Weights{
			OutOfOrder:      1.0,
			OutOfTimeWindow: 0.3,
			MissingPath:     0.5,
		},
	}
	v := New(cfg, store)

	// Pre-populate with mixed data
	baseTime := time.Now()
	for i := 0; i < 50; i++ {
		store.Add(buffer.Request{
			Fingerprint: "user1",
			Path:        cfg.ValidPath[i%len(cfg.ValidPath)],
			Timestamp:   baseTime.Add(time.Duration(i) * 100 * time.Millisecond),
		})
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		v.CalculateScore("user1")
	}
}

// BenchmarkFilterValidPaths benchmarks path filtering
func BenchmarkFilterValidPaths(b *testing.B) {
	validPaths := []string{"/a", "/b", "/c", "/d"}

	history := make([]buffer.Request, 100)
	baseTime := time.Now()
	for i := 0; i < 100; i++ {
		history[i] = buffer.Request{
			Fingerprint: "user1",
			Path:        fmt.Sprintf("/path%d", i%10),
			Timestamp:   baseTime.Add(time.Duration(i) * time.Millisecond),
		}
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		filterValidPaths(history, validPaths)
	}
}
