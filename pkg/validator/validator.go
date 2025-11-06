package validator

import (
	"fmt"
	"snowprint/pkg/buffer"
	"snowprint/pkg/config"
)

// Violation represents a single violation detected
type Violation struct {
	Type    string  `json:"type"`
	Weight  float64 `json:"weight"`
	Details string  `json:"details"`
}

// Result represents the result of request validation
type Result struct {
	Score      float64     `json:"score"`
	Threshold  float64     `json:"threshold"`
	Anomalous  bool        `json:"anomalous"`
	Violations []Violation `json:"violations"`
	Message    string      `json:"message,omitempty"`
}

// Validator validates request sequences
type Validator struct {
	config *config.Config
	store  *buffer.Store
}

// New creates a new validator
func New(cfg *config.Config, store *buffer.Store) *Validator {
	return &Validator{
		config: cfg,
		store:  store,
	}
}

// Validate validates a request against the configured sequence
// It adds the request to the store and calculates the score
func (v *Validator) Validate(req buffer.Request) Result {
	// First, add the request to the store
	v.store.Add(req)

	// Calculate score for this fingerprint
	return v.CalculateScore(req.Fingerprint)
}

// CalculateScore calculates the anomaly score for a fingerprint
func (v *Validator) CalculateScore(fingerprint string) Result {
	if len(v.config.ValidPath) == 0 {
		return Result{
			Score:     0,
			Threshold: v.config.AnomalyThreshold,
			Anomalous: false,
			Message:   "no valid paths configured",
		}
	}

	// Get the history for this fingerprint
	history := v.store.GetHistory(fingerprint)

	// Filter history to only include valid paths (invalid paths are ignored)
	validRequests := filterValidPaths(history, v.config.ValidPath)

	// If no valid requests yet, score is 0
	if len(validRequests) == 0 {
		return Result{
			Score:      0,
			Threshold:  v.config.AnomalyThreshold,
			Anomalous:  false,
			Violations: []Violation{},
			Message:    "no valid paths recorded yet",
		}
	}

	// Calculate violations
	violations := v.calculateViolations(validRequests)

	// Calculate total score
	score := 0.0
	for _, violation := range violations {
		score += violation.Weight
	}

	return Result{
		Score:      score,
		Threshold:  v.config.AnomalyThreshold,
		Anomalous:  score >= v.config.AnomalyThreshold,
		Violations: violations,
		Message:    fmt.Sprintf("calculated score: %.2f", score),
	}
}

// calculateViolations detects and scores violations
func (v *Validator) calculateViolations(validRequests []buffer.Request) []Violation {
	violations := []Violation{}

	// Check for out of order violations
	outOfOrderViolations := v.detectOutOfOrder(validRequests)
	violations = append(violations, outOfOrderViolations...)

	// Check for out of time window violations
	if len(validRequests) > 1 {
		if timeViolation := v.detectOutOfTimeWindow(validRequests); timeViolation != nil {
			violations = append(violations, *timeViolation)
		}
	}

	// Check for missing paths
	missingPathViolations := v.detectMissingPaths(validRequests)
	violations = append(violations, missingPathViolations...)

	return violations
}

// detectOutOfOrder checks if requests are out of the expected sequence order
func (v *Validator) detectOutOfOrder(validRequests []buffer.Request) []Violation {
	violations := []Violation{}

	// Track the highest path index we've seen so far
	highestIndex := -1

	for _, req := range validRequests {
		// Find the index of this path in the valid sequence
		currentIndex := -1
		for i, path := range v.config.ValidPath {
			if path == req.Path {
				currentIndex = i
				break
			}
		}

		// If this path comes before a previously seen path, it's out of order
		if currentIndex != -1 && currentIndex < highestIndex {
			violations = append(violations, Violation{
				Type:    "out_of_order",
				Weight:  v.config.Weights.OutOfOrder,
				Details: fmt.Sprintf("path %s (index %d) after path index %d", req.Path, currentIndex, highestIndex),
			})
		}

		// Update highest index
		if currentIndex > highestIndex {
			highestIndex = currentIndex
		}
	}

	return violations
}

// detectOutOfTimeWindow checks if requests exceed the time window
func (v *Validator) detectOutOfTimeWindow(validRequests []buffer.Request) *Violation {
	if len(validRequests) < 2 {
		return nil
	}

	firstRequest := validRequests[0]
	lastRequest := validRequests[len(validRequests)-1]

	duration := lastRequest.Timestamp.Sub(firstRequest.Timestamp)
	interval := v.config.GetInterval()

	if duration > interval {
		return &Violation{
			Type:    "out_of_time_window",
			Weight:  v.config.Weights.OutOfTimeWindow,
			Details: fmt.Sprintf("duration %.1fs exceeds interval %.1fs", duration.Seconds(), interval.Seconds()),
		}
	}

	return nil
}

// detectMissingPaths checks which required paths are missing
func (v *Validator) detectMissingPaths(validRequests []buffer.Request) []Violation {
	violations := []Violation{}

	// Create a map of paths we've seen
	seenPaths := make(map[string]bool)
	for _, req := range validRequests {
		seenPaths[req.Path] = true
	}

	// Check for missing paths
	for _, path := range v.config.ValidPath {
		if !seenPaths[path] {
			violations = append(violations, Violation{
				Type:    "missing_path",
				Weight:  v.config.Weights.MissingPath,
				Details: fmt.Sprintf("required path %s not seen", path),
			})
		}
	}

	return violations
}

// filterValidPaths filters requests to only include those in validPaths
func filterValidPaths(requests []buffer.Request, validPaths []string) []buffer.Request {
	validPathSet := make(map[string]bool)
	for _, path := range validPaths {
		validPathSet[path] = true
	}

	var filtered []buffer.Request
	for _, req := range requests {
		if validPathSet[req.Path] {
			filtered = append(filtered, req)
		}
	}

	return filtered
}
