package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(
		slog.NewJSONHandler(buf, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}),
	)
}

func TestLogging(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		statusCode int
	}{
		{"GET request", "GET", "/test", http.StatusOK},
		{"POST request", "POST", "/test", http.StatusCreated},
		{"Not found", "GET", "/missing", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logBuf bytes.Buffer
			logger := newTestLogger(&logBuf)

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				time.Sleep(1 * time.Millisecond)
				w.WriteHeader(tt.statusCode)
			})

			middleware := Logging(logger)(handler)

			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			middleware.ServeHTTP(rec, req)

			if rec.Code != tt.statusCode {
				t.Fatalf("status = %d, want %d", rec.Code, tt.statusCode)
			}

			if logBuf.Len() == 0 {
				t.Fatal("expected log output, got empty")
			}
		})
	}
}

func TestLogging_RequiredFields(t *testing.T) {
	var logBuf bytes.Buffer
	logger := newTestLogger(&logBuf)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	middleware := Logging(logger)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	middleware.ServeHTTP(rec, req)

	lines := bytes.Split(logBuf.Bytes(), []byte("\n"))
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		var entry map[string]interface{}
		if err := json.Unmarshal(line, &entry); err != nil {
			t.Fatalf("invalid JSON log: %v", err)
		}

		required := []string{"method", "path", "status", "duration", "request_id"}
		for _, field := range required {
			if _, ok := entry[field]; !ok {
				t.Errorf("missing log field: %s", field)
			}
		}

		if entry["method"] != "GET" {
			t.Errorf("method = %v, want GET", entry["method"])
		}
		if entry["path"] != "/test" {
			t.Errorf("path = %v, want /test", entry["path"])
		}
		if entry["status"].(float64) != 200 {
			t.Errorf("status = %v, want 200", entry["status"])
		}
		if entry["duration"].(float64) <= 0 {
			t.Errorf("duration = %v, want > 0", entry["duration"])
		}
	}
}

func TestLogging_RequestIDPropagation(t *testing.T) {
	var logBuf bytes.Buffer
	logger := newTestLogger(&logBuf)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// RequestID must run first
	middleware := Logging(logger)(RequestID(handler))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	middleware.ServeHTTP(rec, req)

	lines := bytes.Split(logBuf.Bytes(), []byte("\n"))
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		var entry map[string]interface{}
		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}

		if rid, ok := entry["request_id"].(string); !ok || rid == "" {
			t.Fatal("request_id missing or empty in log")
		}
	}
}
