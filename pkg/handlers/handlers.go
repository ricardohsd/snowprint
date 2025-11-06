package handlers

import (
	"encoding/json"
	"net/http"
	"pedagio/pkg/buffer"
	"pedagio/pkg/validator"
	"strings"
	"time"
)

// Server represents the HTTP server with its dependencies
type Server struct {
	validator *validator.Validator
	store     *buffer.Store
}

// NewServer creates a new server instance
func NewServer(v *validator.Validator, store *buffer.Store) *Server {
	return &Server{
		validator: v,
		store:     store,
	}
}

// HealthHandler handles the /health endpoint
func (s *Server) HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// ValidateRequest represents the incoming validation request
type ValidateRequest struct {
	Fingerprint string `json:"fingerprint"`
	Path        string `json:"path"`
	Timestamp   string `json:"ts"`
}

// ValidateHandler handles the /validate endpoint
func (s *Server) ValidateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ValidateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Parse timestamp
	ts, err := time.Parse("2006-01-02 15:04:05", req.Timestamp)
	if err != nil {
		http.Error(w, "invalid timestamp format", http.StatusBadRequest)
		return
	}

	// Create request object
	request := buffer.Request{
		Fingerprint: req.Fingerprint,
		Path:        req.Path,
		Timestamp:   ts,
	}

	// Validate the request (stores and calculates score)
	result := s.validator.Validate(request)

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

// RecordHandler handles the /record endpoint
// Records a request and calculates score
func (s *Server) RecordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ValidateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Parse timestamp
	ts, err := time.Parse("2006-01-02 15:04:05", req.Timestamp)
	if err != nil {
		http.Error(w, "invalid timestamp format", http.StatusBadRequest)
		return
	}

	// Create request object
	request := buffer.Request{
		Fingerprint: req.Fingerprint,
		Path:        req.Path,
		Timestamp:   ts,
	}

	// Store the request
	s.store.Add(request)

	// Calculate score
	result := s.validator.CalculateScore(request.Fingerprint)

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

// HistoryHandler handles the /history/:fingerprint endpoint
func (s *Server) HistoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract fingerprint from path
	path := r.URL.Path
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		http.Error(w, "fingerprint required", http.StatusBadRequest)
		return
	}

	fingerprint := parts[1]

	// Get history
	history := s.store.GetHistory(fingerprint)

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"fingerprint": fingerprint,
		"history":     history,
	})
}

// SetupRoutes configures all routes for the server
func (s *Server) SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.HealthHandler)
	mux.HandleFunc("/validate", s.ValidateHandler)
	mux.HandleFunc("/record", s.RecordHandler)
	mux.HandleFunc("/history/", s.HistoryHandler)
	return mux
}
