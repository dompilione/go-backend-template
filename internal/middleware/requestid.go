package middleware
import (
	"net/http"
	"context"


	"github.com/google/uuid"
	
)

type contextKey string

const requestIDKey contextKey = "request_id"

// This function receives a handler as a parameter and must return a handler.
// The returned handler wraps the original one.
// When a request comes in, it:
// 1. Generates a UUID
// 2. Derives a new context from the request’s context
// 3. Attaches the request ID to that context
// 4. Sets the response header
// 5. Calls ServeHTTP on the original handler with the modified request
// I used a closure, because we need to use the original input parameter, modify it (but needs to be preserved) with a new context layer, and then pass it along


func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := uuid.New().String()

		ctx := context.WithValue(r.Context(), requestIDKey, reqID)
		r = r.WithContext(ctx)

		w.Header().Set("X-Request-ID", reqID)

		next.ServeHTTP(w, r)
	})
}

// GetRequestID extracts the request ID from a context.
// It returns an empty string if no request ID is present.
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}