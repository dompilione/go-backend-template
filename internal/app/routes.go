package app

import (
	"net/http"

	"go-backend-template/internal/health"
)

type Router interface {
	HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) Route
	ServeHTTP(http.ResponseWriter, *http.Request)
}

// Route interface for method chaining
type Route interface {
	Methods(...string) Route
}


type serveMuxRouter struct {
	mux *http.ServeMux
}

//
// NewRouter
// Creates and returns a non-nil router instance
//

func NewRouter() Router {
	return &serveMuxRouter{
		mux: http.NewServeMux(),
	}
}

//
// ServeHTTP
// Allows the router to act as an http.Handler
//

func (r *serveMuxRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req)
}

//
// HandleFunc
// Registers a route and returns a Route for method chaining
//

func (r *serveMuxRouter) HandleFunc(
	pattern string,
	handler func(http.ResponseWriter, *http.Request),
) Route {
	r.mux.HandleFunc(pattern, handler)
	return &noopRoute{}
}

//
// No-op Route (method chaining only)
//

type noopRoute struct{}

func (r *noopRoute) Methods(_ ...string) Route {
	return r
}

//
// RegisterRoutes
// Centralized route registration
//

func RegisterRoutes(router Router, healthHandler *health.Handler) {
	router.
		HandleFunc("/healthz", healthHandler.ServeHTTP).
		Methods(http.MethodGet)
}
