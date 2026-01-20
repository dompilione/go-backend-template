package health

import (
	"encoding/json"
	"net/http"
	"time"
)

type Handler struct {
	startTime time.Time
}

type Response struct {
	Status        string  `json:"status"`
	UptimeSeconds float64 `json:"uptime_seconds"`
}

func NewHandler(startTime time.Time) *Handler {
	return &Handler{
		startTime: startTime,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Enforce correct path
	if r.URL.Path != "/healthz" {
		http.NotFound(w, r)
		return
	}

	// Enforce method
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	uptime := time.Since(h.startTime).Seconds()

	resp := Response{
		Status:        "ok",
		UptimeSeconds: uptime,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}