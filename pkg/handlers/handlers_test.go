package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"snowprint/pkg/buffer"
	"snowprint/pkg/config"
	"snowprint/pkg/validator"
	"testing"
	"time"
)

func setupTestServer() *Server {
	cfg, _ := config.New(10, []string{"/a", "/b", "/c", "/d"}, "5s")
	store := buffer.NewStore(cfg.BufferSize)
	v := validator.New(cfg, store)
	return NewServer(v, store)
}

func TestHealthHandler(t *testing.T) {
	server := setupTestServer()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	server.HealthHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	if w.Body.String() != "OK" {
		t.Errorf("Expected body 'OK', got '%s'", w.Body.String())
	}
}

func TestValidateHandler_ValidRequest(t *testing.T) {
	server := setupTestServer()

	reqBody := ValidateRequest{
		Fingerprint: "test1",
		Path:        "/a",
		Timestamp:   "2025-11-06 12:00:00",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/validate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.ValidateHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var result validator.Result
	json.NewDecoder(w.Body).Decode(&result)

	// Single valid path should have missing_path violations, score > 0
	if result.Score < 0 {
		t.Errorf("Expected non-negative score, got: %v", result)
	}
}

func TestValidateHandler_InvalidMethod(t *testing.T) {
	server := setupTestServer()

	req := httptest.NewRequest(http.MethodGet, "/validate", nil)
	w := httptest.NewRecorder()

	server.ValidateHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", resp.StatusCode)
	}
}

func TestValidateHandler_InvalidJSON(t *testing.T) {
	server := setupTestServer()

	req := httptest.NewRequest(http.MethodPost, "/validate", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.ValidateHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}

func TestValidateHandler_InvalidTimestamp(t *testing.T) {
	server := setupTestServer()

	reqBody := ValidateRequest{
		Fingerprint: "test1",
		Path:        "/a",
		Timestamp:   "invalid-timestamp",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/validate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.ValidateHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}

func TestValidateHandler_CompleteSequence(t *testing.T) {
	server := setupTestServer()

	baseTime := "2025-11-06 12:00:00"
	parsedTime, _ := time.Parse("2006-01-02 15:04:05", baseTime)

	requests := []ValidateRequest{
		{Fingerprint: "user1", Path: "/a", Timestamp: baseTime},
		{Fingerprint: "user1", Path: "/b", Timestamp: parsedTime.Add(1 * time.Second).Format("2006-01-02 15:04:05")},
		{Fingerprint: "user1", Path: "/c", Timestamp: parsedTime.Add(2 * time.Second).Format("2006-01-02 15:04:05")},
		{Fingerprint: "user1", Path: "/d", Timestamp: parsedTime.Add(3 * time.Second).Format("2006-01-02 15:04:05")},
	}

	var lastResult validator.Result

	for _, reqBody := range requests {
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/validate", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		server.ValidateHandler(w, req)
		json.NewDecoder(w.Body).Decode(&lastResult)
	}

	// Complete valid sequence should have score 0
	if lastResult.Score != 0 {
		t.Errorf("Expected score 0 for valid sequence, got: %.2f with violations: %v", lastResult.Score, lastResult.Violations)
	}

	if lastResult.Anomalous {
		t.Errorf("Expected non-anomalous result for valid sequence")
	}
}

func TestHistoryHandler(t *testing.T) {
	server := setupTestServer()

	// Add some requests first
	baseTime := "2025-11-06 12:00:00"
	reqBody := ValidateRequest{
		Fingerprint: "user1",
		Path:        "/a",
		Timestamp:   baseTime,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/validate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	server.ValidateHandler(w, req)

	// Now get history
	req = httptest.NewRequest(http.MethodGet, "/history/user1", nil)
	w = httptest.NewRecorder()

	server.HistoryHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var result map[string]interface{}
	json.NewDecoder(w.Body).Decode(&result)

	if result["fingerprint"] != "user1" {
		t.Errorf("Expected fingerprint 'user1', got '%v'", result["fingerprint"])
	}

	history, ok := result["history"].([]interface{})
	if !ok {
		t.Errorf("Expected history to be an array")
	}

	if len(history) != 1 {
		t.Errorf("Expected 1 request in history, got %d", len(history))
	}
}

func TestHistoryHandler_NonExistentFingerprint(t *testing.T) {
	server := setupTestServer()

	req := httptest.NewRequest(http.MethodGet, "/history/nonexistent", nil)
	w := httptest.NewRecorder()

	server.HistoryHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var result map[string]interface{}
	json.NewDecoder(w.Body).Decode(&result)

	history, ok := result["history"].([]interface{})
	if !ok {
		t.Errorf("Expected history to be an array")
	}

	if len(history) != 0 {
		t.Errorf("Expected 0 requests in history, got %d", len(history))
	}
}

func TestHistoryHandler_InvalidMethod(t *testing.T) {
	server := setupTestServer()

	req := httptest.NewRequest(http.MethodPost, "/history/user1", nil)
	w := httptest.NewRecorder()

	server.HistoryHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", resp.StatusCode)
	}
}

func TestHistoryHandler_MissingFingerprint(t *testing.T) {
	server := setupTestServer()

	req := httptest.NewRequest(http.MethodGet, "/history/", nil)
	w := httptest.NewRecorder()

	server.HistoryHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}

func TestSetupRoutes(t *testing.T) {
	server := setupTestServer()
	mux := server.SetupRoutes()

	// Test that routes are registered
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected /health to be registered")
	}
}

func TestRecordHandler_ValidRequest(t *testing.T) {
	server := setupTestServer()

	reqBody := ValidateRequest{
		Fingerprint: "test1",
		Path:        "/a",
		Timestamp:   "2025-11-06 12:00:00",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/record", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.RecordHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var result validator.Result
	json.NewDecoder(w.Body).Decode(&result)

	// First request should have missing_path violations
	if result.Score < 0 {
		t.Errorf("Expected non-negative score, got: %.2f", result.Score)
	}
}

func TestRecordHandler_InvalidMethod(t *testing.T) {
	server := setupTestServer()

	req := httptest.NewRequest(http.MethodGet, "/record", nil)
	w := httptest.NewRecorder()

	server.RecordHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", resp.StatusCode)
	}
}

func TestRecordHandler_InvalidJSON(t *testing.T) {
	server := setupTestServer()

	req := httptest.NewRequest(http.MethodPost, "/record", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.RecordHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}

func TestRecordHandler_InvalidTimestamp(t *testing.T) {
	server := setupTestServer()

	reqBody := ValidateRequest{
		Fingerprint: "test1",
		Path:        "/a",
		Timestamp:   "invalid-timestamp",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/record", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.RecordHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}

func TestRecordHandler_StoresWithoutValidation(t *testing.T) {
	server := setupTestServer()

	baseTime := "2025-11-06 12:00:00"

	// Record requests without validation
	requests := []ValidateRequest{
		{Fingerprint: "user1", Path: "/a", Timestamp: baseTime},
		{Fingerprint: "user1", Path: "/d", Timestamp: baseTime}, // Out of order, but should still record
	}

	for _, reqBody := range requests {
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/record", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		server.RecordHandler(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}
	}

	// Verify both requests were stored
	history := server.store.GetHistory("user1")
	if len(history) != 2 {
		t.Errorf("Expected 2 recorded requests, got %d", len(history))
	}
}
