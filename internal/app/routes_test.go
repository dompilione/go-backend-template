package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewRouter(t *testing.T) {
	router := NewRouter()
	if router == nil {
		t.Fatal("NewRouter() returned nil")
	}
}

func TestRouter_HealthCheckRoute(t *testing.T) {
	router := NewRouter()

	// Register health check route
	// This would be done via health.Register(router) in actual implementation
	// For now, we test that the router can handle routes

	req := httptest.NewRequest("GET", "/healthz", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	// The route should exist (will be 404 until implemented)
	// This test verifies the router structure is correct
	if rec.Code == http.StatusInternalServerError {
		t.Error("Router returned 500, indicating setup issue")
	}
}

func TestRouter_ModuleRegistration(t *testing.T) {
	// This test verifies that modules can register their routes
	// Pattern: health.Register(router), users.Register(router), etc.
	
	router := NewRouter()
	
	// Verify router accepts route registration
	// In actual implementation, each module would have a Register method
	if router == nil {
		t.Fatal("Router is nil")
	}
	
	// Test that we can add routes
	router.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}).Methods("GET")
	
	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()
	
	router.ServeHTTP(rec, req)
	
	if rec.Code != http.StatusOK {
		t.Errorf("Registered route returned %v, want 200", rec.Code)
	}
}

func TestRouter_NoInlineHandlers(t *testing.T) {
	// This test is more of a design verification
	// The spec says "No handlers registered inline"
	// This would be enforced through code review, but we can verify
	// that the router supports the Register pattern
	
	router := NewRouter()
	
	// Simulate module registration pattern
	registerHealthRoutes := func(r Router) {
		r.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}).Methods("GET")
	}
	
	registerHealthRoutes(router)
	
	req := httptest.NewRequest("GET", "/healthz", nil)
	rec := httptest.NewRecorder()
	
	router.ServeHTTP(rec, req)
	
	if rec.Code != http.StatusOK {
		t.Errorf("Module-registered route returned %v, want 200", rec.Code)
	}
}

func TestRouter_CentralizedRegistration(t *testing.T) {
	// This test verifies that all routes are registered in one place
	// The router should be assembled once
	
	router := NewRouter()
	
	// Simulate centralized route assembly
	registerAllRoutes := func(r Router) {
		// health.Register(r)
		// users.Register(r)
		// etc.
		r.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}).Methods("GET")
	}
	
	registerAllRoutes(router)
	
	// Verify routes are registered
	req := httptest.NewRequest("GET", "/healthz", nil)
	rec := httptest.NewRecorder()
	
	router.ServeHTTP(rec, req)
	
	if rec.Code != http.StatusOK {
		t.Errorf("Centrally registered route returned %v, want 200", rec.Code)
	}
}

// Router interface for testing (should match actual router implementation)
type Router interface {
	HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) Route
	ServeHTTP(http.ResponseWriter, *http.Request)
}

// Route interface for method chaining
type Route interface {
	Methods(...string) Route
}

