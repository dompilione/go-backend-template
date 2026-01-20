package users

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"
)


type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	handler := &Handler{
		service: service,
	}
	return handler
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req struct {
		Email string 	`json:"email"`
		Role string 	`json:"role"`
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to read request body"})
        return
	}

	if err := json.Unmarshal(body, &req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid json"})
		return
	}

	if req.Email == "" || req.Role == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "email and role are required"})
		return
	}

	user, err := h.service.CreateUser(r.Context(), req.Email, req.Role)
	if err != nil {
		statusCode := mapErrorToStatusCode(err)
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(user)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Check method
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	
	// Extract ID from path: /api/users/{id}
	path := r.URL.Path
	if !strings.HasPrefix(path, "/api/users/") {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	
	// Extract the ID part after "/api/users/"
	idStr := strings.TrimPrefix(path, "/api/users/")
	if idStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "user ID is required"})
		return
	}
	
	// Parse UUID
	id, err := uuid.Parse(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid user ID format"})
		return
	}
	
	// Call service (now h.service works because receiver is h)
	user, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		statusCode := mapErrorToStatusCode(err)
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	
	// Return success
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}

func mapErrorToStatusCode(err error) int {
    errMsg := err.Error()
    
    // Check for validation errors
    if strings.Contains(errMsg, "invalid") || 
       strings.Contains(errMsg, "cannot be empty") ||
       strings.Contains(errMsg, "required") {
        return http.StatusBadRequest
    }
    
    // Check for duplicate email (you'll need to identify this error from repository)
    // This might come from a database unique constraint error
    if strings.Contains(errMsg, "duplicate") || 
       strings.Contains(errMsg, "already exists") {
        return http.StatusConflict
    }
    
    // Default to 500 for other errors
    return http.StatusInternalServerError
}