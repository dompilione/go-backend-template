package users

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"errors"
)

type Repository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
}

type postgresRepository struct {
	db		*sql.DB

}

func NewRepository(db *sql.DB) Repository {
	return &postgresRepository{
		db: db,
	}
}

func (r *postgresRepository) Create(ctx context.Context, user *User) error {
	query := "INSERT INTO users (id, email, role, created_at) VALUES ($1, $2, $3, $4)"
	_, err  := r.db.ExecContext(ctx, query, user.ID, user.Email, user.Role, user.CreatedAt)
	return err 
}

func (r *postgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	var user User
	query := "SELECT id, email, role, created_at FROM users WHERE id = $1"
	err := r.db.QueryRowContext(ctx, query, id).Scan(&user.ID, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("User not found.")
		}
		return nil, err
	}
	return &user, nil
}

func (r *postgresRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	query := "SELECT id, email, role, created_at FROM users WHERE email = $1"
	err := r.db.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("User not found.")
		}
		return nil, err
	}
	return &user, nil
}