package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHandler_HealthCheck(t *testing.T) {
	// Create handler with start time
	startTime := time.Now()
	handler := NewHandler(startTime)

	tests := []struct {
		name           string
		method         string
		path           string
		wantStatus     int
		wantResponse   HealthResponse
		validateUptime bool
	}{
		{
			name:           "GET /healthz returns 200",
			method:         "GET",
			path:           "/healthz",
			wantStatus:     http.StatusOK,
			wantResponse:   HealthResponse{Status: "ok"},
			validateUptime: true,
		},
		{
			name:       "POST /healthz returns 405",
			method:     "POST",
			path:       "/healthz",
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "GET /wrong-path returns 404",
			method:     "GET",
			path:       "/wrong-path",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("Status code = %v, want %v", rec.Code, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusOK {
				var response HealthResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}

				if response.Status != tt.wantResponse.Status {
					t.Errorf("Status = %v, want %v", response.Status, tt.wantResponse.Status)
				}

				if tt.validateUptime {
					if response.UptimeSeconds <= 0 {
						t.Errorf("UptimeSeconds = %v, want > 0", response.UptimeSeconds)
					}
				}
			}
		})
	}
}

func TestHandler_ResponseFormat(t *testing.T) {
	startTime := time.Now().Add(-5 * time.Second) // 5 seconds ago
	handler := NewHandler(startTime)

	req := httptest.NewRequest("GET", "/healthz", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Status code = %v, want %v", rec.Code, http.StatusOK)
	}

	var response HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	// Verify response structure
	if response.Status != "ok" {
		t.Errorf("Status = %v, want 'ok'", response.Status)
	}

	// Uptime should be approximately 5 seconds (allow some tolerance)
	if response.UptimeSeconds < 4 || response.UptimeSeconds > 6 {
		t.Errorf("UptimeSeconds = %v, want approximately 5", response.UptimeSeconds)
	}
}

func TestHandler_AlwaysReturns200WhenAlive(t *testing.T) {
	// This test verifies that the health check always returns 200
	// as long as the process is alive, regardless of other conditions
	startTime := time.Now()
	handler := NewHandler(startTime)

	req := httptest.NewRequest("GET", "/healthz", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Health check returned %v, want 200 (process is alive)", rec.Code)
	}
}

func TestHandler_NoAuthRequired(t *testing.T) {
	// This test verifies that the health check endpoint
	// does not require authentication
	startTime := time.Now()
	handler := NewHandler(startTime)

	req := httptest.NewRequest("GET", "/healthz", nil)
	// No auth headers
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Health check with no auth returned %v, want 200", rec.Code)
	}
}

func TestHandler_ContentType(t *testing.T) {
	startTime := time.Now()
	handler := NewHandler(startTime)

	req := httptest.NewRequest("GET", "/healthz", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %v, want 'application/json'", contentType)
	}
}

// HealthResponse represents the expected response structure
type HealthResponse struct {
	Status       string  `json:"status"`
	UptimeSeconds float64 `json:"uptime_seconds"`
}

