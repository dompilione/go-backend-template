package users

import (
	"net/http"
	
	"go-backend-template/internal/app"
)

func Register(router app.Router, handler *Handler) {
	router.
		HandleFunc("/api/users", handler.CreateUser).
		Methods(http.MethodPost)
	
	// For http.ServeMux, we need to handle the path variable in the handler
	// Register a pattern that matches /api/users/ followed by anything
	router.
		HandleFunc("/api/users/", handler.GetByID).
		Methods(http.MethodGet)
}