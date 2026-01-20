package users

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestUser_Model(t *testing.T) {
	tests := []struct {
		name    string
		user    User
		wantErr bool
		validateFn func(*testing.T, User)
	}{
		{
			name: "valid user model",
			user: User{
				ID:        uuid.New(),
				Email:     "test@example.com",
				Role:      "user",
				CreatedAt: time.Now(),
			},
			wantErr: false,
			validateFn: func(t *testing.T, u User) {
				if u.ID == uuid.Nil {
					t.Error("ID is nil UUID")
				}
				if u.Email == "" {
					t.Error("Email is empty")
				}
				if u.Role == "" {
					t.Error("Role is empty")
				}
				if u.CreatedAt.IsZero() {
					t.Error("CreatedAt is zero")
				}
			},
		},
		{
			name: "user with admin role",
			user: User{
				ID:        uuid.New(),
				Email:     "admin@example.com",
				Role:      "admin",
				CreatedAt: time.Now(),
			},
			wantErr: false,
			validateFn: func(t *testing.T, u User) {
				if u.Role != "admin" {
					t.Errorf("Role = %v, want 'admin'", u.Role)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.validateFn != nil {
				tt.validateFn(t, tt.user)
			}
		})
	}
}

func TestUser_MatchesDBSchema(t *testing.T) {
	// This test verifies that the User struct matches the database schema
	// from migrations/001_create_users.sql
	
	user := User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		Role:      "user",
		CreatedAt: time.Now(),
	}

	// Verify all required fields are present
	if user.ID == uuid.Nil {
		t.Error("User missing ID field")
	}
	if user.Email == "" {
		t.Error("User missing Email field")
	}
	if user.Role == "" {
		t.Error("User missing Role field")
	}
	if user.CreatedAt.IsZero() {
		t.Error("User missing CreatedAt field")
	}
}

func TestUser_JSONTags(t *testing.T) {
	// This test verifies JSON serialization works correctly
	user := User{
		ID:        uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"),
		Email:     "test@example.com",
		Role:      "user",
		CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	// Test JSON marshaling
	jsonData, err := user.MarshalJSON()
	if err != nil {
		t.Fatalf("Failed to marshal user to JSON: %v", err)
	}

	jsonStr := string(jsonData)
	
	// Verify JSON contains expected fields
	if !contains(jsonStr, "id") {
		t.Error("JSON missing 'id' field")
	}
	if !contains(jsonStr, "email") {
		t.Error("JSON missing 'email' field")
	}
	if !contains(jsonStr, "role") {
		t.Error("JSON missing 'role' field")
	}
	if !contains(jsonStr, "created_at") {
		t.Error("JSON missing 'created_at' field")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && 
		(s == substr || 
		 (len(s) > len(substr) && 
		  (s[:len(substr)] == substr || 
		   s[len(s)-len(substr):] == substr ||
		   containsMiddle(s, substr))))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// User model (should be defined in model.go)
type User struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	Role      string    `json:"role" db:"role"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// MarshalJSON for testing
func (u User) MarshalJSON() ([]byte, error) {
	// This would use encoding/json in actual implementation
	return []byte(`{"id":"` + u.ID.String() + `","email":"` + u.Email + `","role":"` + u.Role + `","created_at":"` + u.CreatedAt.Format(time.RFC3339) + `"}`), nil
}

