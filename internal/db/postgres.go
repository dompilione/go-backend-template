package db

import (
	"database/sql"
	"time"
	"context"
	"errors"

	_ "github.com/lib/pq"
)

type Postgres struct {
	DB *sql.DB
}

func NewPostgres(databaseURL string) (*Postgres, error) {
	if databaseURL == "" {
			return nil, errors.New("database URL is empty")
		}
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, err
	}

	postgres := &Postgres{
        DB: db,
    }

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
		
	if err := postgres.Ping(ctx); err != nil {
        db.Close()
        return nil, err
    }

	return postgres, nil
}

func (p *Postgres) Close() error {
    return p.DB.Close()
}


func (p *Postgres) Ping(ctx context.Context) error {
    return p.DB.PingContext(ctx)
}

func (p *Postgres) QueryRow(
    ctx context.Context,
    query string,
    args ...any,
) *sql.Row {
    return p.DB.QueryRowContext(ctx, query, args...)
}

func (p *Postgres) Exec(
    ctx context.Context,
    query string,
    args ...any,
) (sql.Result, error) {
    return p.DB.ExecContext(ctx, query, args...)
}

func (p *Postgres) Query(
    ctx context.Context,
    query string,
    args ...any,
) (*sql.Rows, error) {
    return p.DB.QueryContext(ctx, query, args...)
}