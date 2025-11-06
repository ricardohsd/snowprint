# Snowprint - Request Pattern Detection API

Snowprint is a Golang web API that detects abnormal request patterns by validating request sequences and timing intervals.

## Features

- **Weighted Scoring System**: Calculates anomaly scores based on configurable weights for different violations
- **Pattern Detection**: Validates that requests follow a configured sequence of paths
- **Circular Buffer**: Stores request history per fingerprint with configurable size
- **Time-based Validation**: Ensures requests occur within specified time intervals
- **Path Filtering**: Ignores paths not in the valid sequence (invalid paths don't affect scoring)
- **Modular Architecture**: Clean separation of concerns with dedicated packages

## Project Structure

```
snowprint/
├── main.go              # Application entry point
├── config.json          # Configuration file
├── README.md            # Documentation
└── pkg/                 # Package modules
    ├── config/          # Configuration management
    │   └── config.go
    ├── buffer/          # Circular buffer implementation
    │   ├── buffer.go
    │   └── buffer_test.go
    ├── validator/       # Request validation logic
    │   ├── validator.go
    │   └── validator_test.go
    └── handlers/        # HTTP handlers
        ├── handlers.go
        └── handlers_test.go
```

## Configuration

Create a `config.json` file with the following structure:

```json
{
  "buffer_size": 5,
  "valid_path": ["/a", "/b", "/c", "/d"],
  "interval": "5s",
  "weights": {
    "out_of_order": 1.0,
    "out_of_time_window": 0.3,
    "missing_path": 0.5
  },
  "anomaly_threshold": 1.0
}
```

### Configuration Fields

- `buffer_size`: Maximum number of requests to store per fingerprint
- `valid_path`: Array of paths that must appear in order
- `interval`: Maximum time duration between first and last request (e.g., "5s", "1m", "30s")
- `weights`: Scoring weights for different violation types:
  - `out_of_order`: Weight added for each request that comes before a previously seen path in the sequence
  - `out_of_time_window`: Weight added when requests exceed the time interval
  - `missing_path`: Weight added for each required path not yet seen
- `anomaly_threshold`: Score threshold above which a fingerprint is marked as anomalous

**Note**: If weights are not specified, default values (1.0, 0.3, 0.5) are used.

## API Endpoints

### GET /health
Health check endpoint.

**Response**: `200 OK`

### POST /validate
Stores a request and calculates an anomaly score based on configured weights.

**Request Body**:
```json
{
  "fingerprint": "user123",
  "path": "/a",
  "ts": "2025-11-06 12:12:00"
}
```

**Response**:
```json
{
  "score": 1.5,
  "threshold": 1.0,
  "anomalous": true,
  "violations": [
    {
      "type": "out_of_order",
      "weight": 1.0,
      "details": "path /b (index 1) after path index 3"
    },
    {
      "type": "missing_path",
      "weight": 0.5,
      "details": "required path /c not seen"
    }
  ],
  "message": "calculated score: 1.50"
}
```

**Scoring Logic**:
- Stores the request in the circular buffer
- Calculates score on **every request** (not just trigger path)
- Invalid paths (not in `valid_path`) are ignored and don't affect scoring
- Detects violations:
  - **Out of order**: When a path appears before a previously seen path in the sequence
  - **Missing paths**: When required paths haven't been seen yet
  - **Out of time window**: When time between first and last request exceeds `interval`
- Returns score, threshold, anomalous flag, and detailed violations

### POST /record
Stores a request and calculates score (same as /validate).

**Request Body**:
```json
{
  "fingerprint": "user123",
  "path": "/a",
  "ts": "2025-11-06 12:12:00"
}
```

**Response**:
```json
{
  "score": 0.5,
  "threshold": 1.0,
  "anomalous": false,
  "violations": [
    {
      "type": "missing_path",
      "weight": 0.5,
      "details": "required path /b not seen"
    }
  ],
  "message": "calculated score: 0.50"
}
```

**Behavior**:
- Identical to `/validate` - both endpoints store and calculate score
- Use `/record` when you want to semantically indicate "recording" vs "validating"

### GET /history/:fingerprint
Returns the request history for a specific fingerprint.

**Response**:
```json
{
  "fingerprint": "user123",
  "history": [
    {
      "fingerprint": "user123",
      "path": "/a",
      "ts": "2025-11-06T12:12:00Z"
    }
  ]
}
```

## Scoring Examples

### Example 1: Valid Sequence (Score = 0)
```
Requests: /a, /b, /c, /d (within 5s)
Score: 0.0
Violations: none
Anomalous: false
```

### Example 2: Out of Order (Score = 1.0)
```
Requests: /a, /d, /b
Score: 1.0 (1 out_of_order violation: /b after /d)
Violations: [out_of_order]
Anomalous: true (>= threshold of 1.0)
```

### Example 3: Missing Paths (Score = 1.0)
```
Requests: /a, /d
Score: 1.0 (2 missing_path violations: /b and /c, 0.5 each)
Violations: [missing_path, missing_path]
Anomalous: true
```

### Example 4: Time Window Exceeded (Score = 0.3)
```
Requests: /a, /b, /c, /d (over 6 seconds, interval is 5s)
Score: 0.3 (1 out_of_time_window violation)
Violations: [out_of_time_window]
Anomalous: false (< threshold of 1.0)
```

### Example 5: Multiple Violations (Score = 1.8)
```
Requests: /a, /d, /b (out of order + missing path + time exceeded)
Score: 1.8
Violations: [out_of_order (1.0), missing_path (0.5), out_of_time_window (0.3)]
Anomalous: true
```

### Example 6: Invalid Paths Ignored (Score = 0)
```
Requests: /a, /x, /b, /y, /c, /z, /d (x, y, z are not in valid_path)
Score: 0.0 (invalid paths ignored)
Violations: none
Anomalous: false
```

## Running the Application

```bash
# Build
go build -o snowprint

# Run with default config
./snowprint

# Run with custom config and port
./snowprint -config custom-config.json -port 3000
```

## Example Usage

```bash
# Start the server
./snowprint

# Valid sequence: /a, /x, /b, /c, /y, /d
curl -X POST http://localhost:8080/validate \
  -H "Content-Type: application/json" \
  -d '{"fingerprint": "user1", "path": "/a", "ts": "2025-11-06 12:00:00"}'

curl -X POST http://localhost:8080/validate \
  -H "Content-Type: application/json" \
  -d '{"fingerprint": "user1", "path": "/x", "ts": "2025-11-06 12:00:01"}'

curl -X POST http://localhost:8080/validate \
  -H "Content-Type: application/json" \
  -d '{"fingerprint": "user1", "path": "/b", "ts": "2025-11-06 12:00:02"}'

curl -X POST http://localhost:8080/validate \
  -H "Content-Type: application/json" \
  -d '{"fingerprint": "user1", "path": "/c", "ts": "2025-11-06 12:00:03"}'

curl -X POST http://localhost:8080/validate \
  -H "Content-Type: application/json" \
  -d '{"fingerprint": "user1", "path": "/y", "ts": "2025-11-06 12:00:04"}'

curl -X POST http://localhost:8080/validate \
  -H "Content-Type: application/json" \
  -d '{"fingerprint": "user1", "path": "/d", "ts": "2025-11-06 12:00:05"}'
# Response: {"valid": true, "message": "valid sequence detected"}

# Check history
curl http://localhost:8080/history/user1

# Record requests without validation
curl -X POST http://localhost:8080/record \
  -H "Content-Type: application/json" \
  -d '{"fingerprint": "user2", "path": "/a", "ts": "2025-11-06 12:00:00"}'
# Response: {"recorded": true, "message": "request recorded successfully"}

curl -X POST http://localhost:8080/record \
  -H "Content-Type: application/json" \
  -d '{"fingerprint": "user2", "path": "/z", "ts": "2025-11-06 12:00:01"}'
# Both requests are stored regardless of path validity
```

## Invalid Sequences

The following sequences would be marked as invalid:

- `/a, /d` - Missing intermediate paths
- `/x, /d` - Missing required paths from the start
- `/d` - Starting with the last path without preceding sequence
- `/a, /b, /d` - Missing path `/c`
- Requests outside the time interval (e.g., more than 5 seconds between first and last)
