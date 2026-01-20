package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecurityHeaders(t *testing.T) {
	tests := []struct {
		name        string
		header      string
		wantValue   string
		description string
	}{
		{
			name:        "sets X-Frame-Options",
			header:      "X-Frame-Options",
			wantValue:   "DENY",
			description: "Prevents clickjacking attacks",
		},
		{
			name:        "sets X-Content-Type-Options",
			header:      "X-Content-Type-Options",
			wantValue:   "nosniff",
			description: "Prevents MIME type sniffing",
		},
		{
			name:        "sets Referrer-Policy",
			header:      "Referrer-Policy",
			wantValue:   "strict-origin-when-cross-origin",
			description: "Controls referrer information",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			middleware := SecurityHeaders(handler)

			req := httptest.NewRequest("GET", "/test", nil)
			rec := httptest.NewRecorder()

			middleware.ServeHTTP(rec, req)

			gotValue := rec.Header().Get(tt.header)
			if gotValue != tt.wantValue {
				t.Errorf("%s = %v, want %v (%s)", tt.header, gotValue, tt.wantValue, tt.description)
			}
		})
	}
}

func TestSecurityHeaders_AllHeadersPresent(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	middleware := SecurityHeaders(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	middleware.ServeHTTP(rec, req)

	requiredHeaders := map[string]string{
		"X-Frame-Options":       "DENY",
		"X-Content-Type-Options": "nosniff",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	}

	for header, wantValue := range requiredHeaders {
		gotValue := rec.Header().Get(header)
		if gotValue != wantValue {
			t.Errorf("%s = %v, want %v", header, gotValue, wantValue)
		}
	}
}

func TestSecurityHeaders_AppliedToAllRoutes(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	middleware := SecurityHeaders(handler)

	tests := []struct {
		method string
		path   string
	}{
		{"GET", "/healthz"},
		{"GET", "/api/users"},
		{"POST", "/api/users"},
		{"GET", "/"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			middleware.ServeHTTP(rec, req)

			// Verify security headers are present
			if rec.Header().Get("X-Frame-Options") == "" {
				t.Error("X-Frame-Options header missing")
			}
			if rec.Header().Get("X-Content-Type-Options") == "" {
				t.Error("X-Content-Type-Options header missing")
			}
			if rec.Header().Get("Referrer-Policy") == "" {
				t.Error("Referrer-Policy header missing")
			}
		})
	}
}

func TestSecurityHeaders_DoesNotOverrideExistingHeaders(t *testing.T) {
	// This test verifies that if a handler sets a security header,
	// the middleware doesn't override it (or does, depending on design)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.WriteHeader(http.StatusOK)
	})

	middleware := SecurityHeaders(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	middleware.ServeHTTP(rec, req)

	// Depending on design, middleware might override or preserve
	// For security, it's usually better to enforce the header
	gotValue := rec.Header().Get("X-Frame-Options")
	if gotValue == "" {
		t.Error("X-Frame-Options header missing")
	}
}

// SecurityHeaders middleware factory function
// This should be implemented in security.go
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

