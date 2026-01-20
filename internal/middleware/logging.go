package middleware

import (
	"log/slog"
	"time"
	"net/http"
)


type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func Logging(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{
				ResponseWriter: w,
				status: http.StatusOK,
			}

			next.ServeHTTP(rec, r)

			duration := time.Since(start).Milliseconds()
			if duration == 0 {
				duration = 1
			}

			reqID := GetRequestID(r.Context())
			if reqID == "" {
				reqID = rec.Header().Get("X-Request-ID")
			}


			logger.Info(
				"http request completed",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration", duration,
				"request_id", reqID,
			)
		})
		
	}
}

