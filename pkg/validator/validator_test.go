package validator

import (
	"snowprint/pkg/buffer"
	"snowprint/pkg/config"
	"testing"
	"time"
)

func TestValidate_CompleteValidSequence(t *testing.T) {
	testCfg, _ := config.New(10, []string{"/a", "/b", "/c", "/d"}, "5s")
	store := buffer.NewStore(10)
	v := New(testCfg, store)

	baseTime := time.Now()

	// Send valid sequence: /a, /b, /c, /d
	requests := []buffer.Request{
		{Fingerprint: "user1", Path: "/a", Timestamp: baseTime},
		{Fingerprint: "user1", Path: "/b", Timestamp: baseTime.Add(1 * time.Second)},
		{Fingerprint: "user1", Path: "/c", Timestamp: baseTime.Add(2 * time.Second)},
		{Fingerprint: "user1", Path: "/d", Timestamp: baseTime.Add(3 * time.Second)},
	}

	for _, req := range requests {
		v.Validate(req)
	}

	// Final score should be 0 (no violations)
	result := v.CalculateScore("user1")
	if result.Score != 0 {
		t.Errorf("Expected score 0 for valid sequence, got: %.2f with violations: %v", result.Score, result.Violations)
	}
	if result.Anomalous {
		t.Errorf("Expected non-anomalous result for valid sequence")
	}
}

func TestValidate_ValidSequenceWithIgnoredPaths(t *testing.T) {
	testCfg, _ := config.New(10, []string{"/a", "/b", "/c", "/d"}, "5s")
	store := buffer.NewStore(10)
	v := New(testCfg, store)

	baseTime := time.Now()

	// Send sequence: /a, /x, /b, /c, /y, /d (x and y should be ignored)
	requests := []buffer.Request{
		{Fingerprint: "user2", Path: "/a", Timestamp: baseTime},
		{Fingerprint: "user2", Path: "/x", Timestamp: baseTime.Add(1 * time.Second)},
		{Fingerprint: "user2", Path: "/b", Timestamp: baseTime.Add(2 * time.Second)},
		{Fingerprint: "user2", Path: "/c", Timestamp: baseTime.Add(3 * time.Second)},
		{Fingerprint: "user2", Path: "/y", Timestamp: baseTime.Add(4 * time.Second)},
		{Fingerprint: "user2", Path: "/d", Timestamp: baseTime.Add(5 * time.Second)},
	}

	for _, req := range requests {
		v.Validate(req)
	}

	// Should have score 0 (invalid paths ignored)
	result := v.CalculateScore("user2")
	if result.Score != 0 {
		t.Errorf("Expected score 0 with ignored paths, got: %.2f with violations: %v", result.Score, result.Violations)
	}
}

func TestValidate_OutOfOrder(t *testing.T) {
	testCfg, _ := config.New(10, []string{"/a", "/b", "/c", "/d"}, "5s")
	store := buffer.NewStore(10)
	v := New(testCfg, store)

	baseTime := time.Now()

	// Send out of order: /a, /d, /b (d before b is out of order)
	requests := []buffer.Request{
		{Fingerprint: "user3", Path: "/a", Timestamp: baseTime},
		{Fingerprint: "user3", Path: "/d", Timestamp: baseTime.Add(1 * time.Second)},
		{Fingerprint: "user3", Path: "/b", Timestamp: baseTime.Add(2 * time.Second)},
	}

	for _, req := range requests {
		v.Validate(req)
	}

	result := v.CalculateScore("user3")

	// Should have out_of_order violations (b after d is out of order)
	if result.Score == 0 {
		t.Errorf("Expected non-zero score for out of order sequence, got: %v", result)
	}

	// Check for out_of_order violation
	hasOutOfOrder := false
	for _, v := range result.Violations {
		if v.Type == "out_of_order" {
			hasOutOfOrder = true
			break
		}
	}
	if !hasOutOfOrder {
		t.Errorf("Expected out_of_order violation, got violations: %v", result.Violations)
	}
}

func TestValidate_MissingPaths(t *testing.T) {
	testCfg, _ := config.New(10, []string{"/a", "/b", "/c", "/d"}, "5s")
	store := buffer.NewStore(10)
	v := New(testCfg, store)

	baseTime := time.Now()

	// Send incomplete sequence: /a, /d (missing /b and /c)
	requests := []buffer.Request{
		{Fingerprint: "user4", Path: "/a", Timestamp: baseTime},
		{Fingerprint: "user4", Path: "/d", Timestamp: baseTime.Add(1 * time.Second)},
	}

	for _, req := range requests {
		v.Validate(req)
	}

	result := v.CalculateScore("user4")

	// Should have missing_path violations for /b and /c
	if result.Score == 0 {
		t.Errorf("Expected non-zero score for missing paths, got: %v", result)
	}

	// Count missing_path violations
	missingCount := 0
	for _, v := range result.Violations {
		if v.Type == "missing_path" {
			missingCount++
		}
	}
	if missingCount != 2 {
		t.Errorf("Expected 2 missing_path violations, got %d: %v", missingCount, result.Violations)
	}
}

func TestValidate_TimeIntervalExceeded(t *testing.T) {
	testCfg, _ := config.New(10, []string{"/a", "/b", "/c", "/d"}, "3s")
	store := buffer.NewStore(10)
	v := New(testCfg, store)

	baseTime := time.Now()

	// Send sequence that exceeds time interval
	requests := []buffer.Request{
		{Fingerprint: "user5", Path: "/a", Timestamp: baseTime},
		{Fingerprint: "user5", Path: "/b", Timestamp: baseTime.Add(1 * time.Second)},
		{Fingerprint: "user5", Path: "/c", Timestamp: baseTime.Add(2 * time.Second)},
		{Fingerprint: "user5", Path: "/d", Timestamp: baseTime.Add(5 * time.Second)}, // Exceeds 3s interval
	}

	for _, req := range requests {
		v.Validate(req)
	}

	result := v.CalculateScore("user5")

	// Should have out_of_time_window violation
	hasTimeViolation := false
	for _, v := range result.Violations {
		if v.Type == "out_of_time_window" {
			hasTimeViolation = true
			break
		}
	}
	if !hasTimeViolation {
		t.Errorf("Expected out_of_time_window violation, got violations: %v", result.Violations)
	}
}

func TestValidate_OnlyInvalidPaths(t *testing.T) {
	testCfg, _ := config.New(10, []string{"/a", "/b", "/c", "/d"}, "5s")
	store := buffer.NewStore(10)
	v := New(testCfg, store)

	baseTime := time.Now()

	// Send only invalid paths: /x, /y, /z
	requests := []buffer.Request{
		{Fingerprint: "user6", Path: "/x", Timestamp: baseTime},
		{Fingerprint: "user6", Path: "/y", Timestamp: baseTime.Add(1 * time.Second)},
		{Fingerprint: "user6", Path: "/z", Timestamp: baseTime.Add(2 * time.Second)},
	}

	for _, req := range requests {
		v.Validate(req)
	}

	result := v.CalculateScore("user6")

	// Invalid paths are ignored, so score should be 0
	if result.Score != 0 {
		t.Errorf("Expected score 0 for only invalid paths, got: %.2f", result.Score)
	}
}

func TestValidate_DifferentFingerprints(t *testing.T) {
	testCfg, _ := config.New(10, []string{"/a", "/b", "/c", "/d"}, "5s")
	store := buffer.NewStore(10)
	v := New(testCfg, store)

	baseTime := time.Now()

	// user7 sends valid sequence
	v.Validate(buffer.Request{Fingerprint: "user7", Path: "/a", Timestamp: baseTime})
	v.Validate(buffer.Request{Fingerprint: "user7", Path: "/b", Timestamp: baseTime.Add(1 * time.Second)})
	v.Validate(buffer.Request{Fingerprint: "user7", Path: "/c", Timestamp: baseTime.Add(2 * time.Second)})
	v.Validate(buffer.Request{Fingerprint: "user7", Path: "/d", Timestamp: baseTime.Add(3 * time.Second)})

	// user8 sends incomplete sequence
	v.Validate(buffer.Request{Fingerprint: "user8", Path: "/a", Timestamp: baseTime})
	v.Validate(buffer.Request{Fingerprint: "user8", Path: "/d", Timestamp: baseTime.Add(1 * time.Second)})

	result7 := v.CalculateScore("user7")
	result8 := v.CalculateScore("user8")

	if result7.Score != 0 {
		t.Errorf("Expected user7 to have score 0, got: %.2f", result7.Score)
	}

	if result8.Score == 0 {
		t.Errorf("Expected user8 to have non-zero score, got: %.2f", result8.Score)
	}
}

func TestCalculateScore_AnomalyThreshold(t *testing.T) {
	testCfg, _ := config.New(10, []string{"/a", "/b", "/c", "/d"}, "5s")
	testCfg.AnomalyThreshold = 0.8
	store := buffer.NewStore(10)
	v := New(testCfg, store)

	baseTime := time.Now()

	// Send out of order to trigger violations
	v.Validate(buffer.Request{Fingerprint: "user9", Path: "/a", Timestamp: baseTime})
	v.Validate(buffer.Request{Fingerprint: "user9", Path: "/d", Timestamp: baseTime.Add(1 * time.Second)})

	result := v.CalculateScore("user9")

	// Score should be >= threshold, marking it as anomalous
	if result.Score >= result.Threshold && !result.Anomalous {
		t.Errorf("Expected anomalous=true when score (%.2f) >= threshold (%.2f)", result.Score, result.Threshold)
	}
}
