package config

import (
	"encoding/json"
	"os"
	"time"
)

// Weights represents scoring weights for different violations
type Weights struct {
	OutOfOrder       float64 `json:"out_of_order"`
	OutOfTimeWindow  float64 `json:"out_of_time_window"`
	MissingPath      float64 `json:"missing_path"`
}

// Config represents the application configuration
type Config struct {
	BufferSize        int           `json:"buffer_size"`
	ValidPath         []string      `json:"valid_path"`
	Interval          string        `json:"interval"`
	Weights           Weights       `json:"weights"`
	AnomalyThreshold  float64       `json:"anomaly_threshold"`
	interval          time.Duration // parsed interval
}

// LoadConfig loads configuration from a JSON file
func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	// Parse the interval string to duration
	config.interval, err = time.ParseDuration(config.Interval)
	if err != nil {
		return nil, err
	}

	// Set default weights if not provided
	if config.Weights.OutOfOrder == 0 && config.Weights.OutOfTimeWindow == 0 && config.Weights.MissingPath == 0 {
		config.Weights = Weights{
			OutOfOrder:      1.0,
			OutOfTimeWindow: 0.3,
			MissingPath:     0.5,
		}
	}

	// Set default threshold if not provided
	if config.AnomalyThreshold == 0 {
		config.AnomalyThreshold = 1.0
	}

	return &config, nil
}

// New creates a new Config with the given parameters
// This is useful for testing
func New(bufferSize int, validPath []string, intervalStr string) (*Config, error) {
	interval, err := time.ParseDuration(intervalStr)
	if err != nil {
		return nil, err
	}

	return &Config{
		BufferSize: bufferSize,
		ValidPath:  validPath,
		Interval:   intervalStr,
		interval:   interval,
		Weights: Weights{
			OutOfOrder:      1.0,
			OutOfTimeWindow: 0.3,
			MissingPath:     0.5,
		},
		AnomalyThreshold: 1.0,
	}, nil
}

// GetInterval returns the parsed interval duration
func (c *Config) GetInterval() time.Duration {
	// Lazy parse if not already parsed (for tests)
	if c.interval == 0 && c.Interval != "" {
		c.interval, _ = time.ParseDuration(c.Interval)
	}
	return c.interval
}
