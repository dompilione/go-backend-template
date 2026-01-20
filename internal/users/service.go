package users

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateUser(ctx context.Context, email, role string) (*User, error) {
	validEmail := emailValidator(email)
	if validEmail != nil {
		return nil, validEmail
	}
	validRole := roleValidator(role)
	if validRole != nil {
		return nil, validRole
	}
	user := &User{
		ID:        uuid.New(),
		Email:     email,
		Role:      role,
		CreatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	if id == uuid.Nil {
		return nil, errors.New("user ID cannot be empty")
	}
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	validEmail := emailValidator(email)
	if validEmail != nil {
		return nil, validEmail
	}
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func emailValidator(email string) error {
	if email == "" {
		return errors.New("Email cannot be empty")
	}
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return errors.New("invalid email format")
	}
	return nil
}

func roleValidator(role string) error {
	if role == "" {
		return errors.New("Role cannot be empty")
	}
	if role != "admin" && role != "user" {
		return errors.New("Invalid role")
	}
	return nil
}