package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func testLogger(buf *bytes.Buffer) *slog.Logger {
	handler := slog.NewTextHandler(buf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	return slog.New(handler)
}

func TestRequestID_GeneratesHeader(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mw := RequestID(handler)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	mw.ServeHTTP(rec, req)

	id := rec.Header().Get("X-Request-ID")
	if id == "" {
		t.Fatal("X-Request-ID header is empty")
	}

	if _, err := uuid.Parse(id); err != nil {
		t.Fatalf("X-Request-ID is not a valid UUID: %v", err)
	}
}

func TestRequestID_IgnoresIncomingHeader(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mw := RequestID(handler)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "incoming-id")

	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	id := rec.Header().Get("X-Request-ID")
	if id == "incoming-id" {
		t.Fatal("middleware trusted incoming request ID")
	}
}

func TestRequestID_ContextAvailable(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := GetRequestID(r.Context())
		if id == "" {
			t.Fatal("request ID not found in context")
		}
		w.WriteHeader(http.StatusOK)
	})

	mw := RequestID(handler)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	mw.ServeHTTP(rec, req)
}

func TestGetRequestID(t *testing.T) {
	tests := []struct {
		name string
		ctx  context.Context
		want string
	}{
		{
			name: "returns ID when present",
			ctx:  context.WithValue(context.Background(), requestIDKey, "test-id"),
			want: "test-id",
		},
		{
			name: "returns empty when missing",
			ctx:  context.Background(),
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetRequestID(tt.ctx); got != tt.want {
				t.Fatalf("GetRequestID() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRecovery_RecoversFromPanic(t *testing.T) {
	var logBuf bytes.Buffer
	logger := testLogger(&logBuf)

	panicHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	mw := Recovery(logger)(panicHandler)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500", rec.Code)
	}

	if !strings.Contains(logBuf.String(), "panic recovered") {
		t.Fatalf("expected panic log, got: %s", logBuf.String())
	}
}

func TestRecovery_PassThroughOnSuccess(t *testing.T) {
	var logBuf bytes.Buffer
	logger := testLogger(&logBuf)

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mw := Recovery(logger)(okHandler)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200", rec.Code)
	}

	if logBuf.Len() != 0 {
		t.Fatalf("expected no logs, got: %s", logBuf.String())
	}
}

func TestRecovery_LogsRequestID(t *testing.T) {
	var logBuf bytes.Buffer
	logger := testLogger(&logBuf)

	handler := RequestID(
		Recovery(logger)(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				panic("fail")
			}),
		),
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !strings.Contains(logBuf.String(), "request_id=") {
		t.Fatalf("expected request_id in logs, got: %s", logBuf.String())
	}
}
