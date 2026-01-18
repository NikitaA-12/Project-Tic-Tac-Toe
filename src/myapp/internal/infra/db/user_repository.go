package db

import (
	"context"
	"fmt"
	"time"

	"myapp/internal/domain/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresUserRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{pool: pool}
}

func (r *PostgresUserRepository) Init(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY,
			login VARCHAR(50) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`
	_, err := r.pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	// Создаем индекс для логина
	indexQuery := `CREATE INDEX IF NOT EXISTS idx_users_login ON users (login)`
	_, err = r.pool.Exec(ctx, indexQuery)
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}

	return nil
}

func (r *PostgresUserRepository) Save(ctx context.Context, user model.User) error {
	query := `
		INSERT INTO users (id, login, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE 
		SET login = $2, password_hash = $3, updated_at = $5
	`

	_, err := r.pool.Exec(ctx, query,
		user.ID,
		user.Login,
		user.PasswordHash,
		user.CreatedAt,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("failed to save user: %w", err)
	}

	return nil
}

func (r *PostgresUserRepository) GetByLogin(ctx context.Context, login string) (model.User, error) {
	var user model.User
	var createdAt, updatedAt time.Time

	query := `SELECT id, login, password_hash, created_at, updated_at FROM users WHERE login = $1`

	err := r.pool.QueryRow(ctx, query, login).Scan(
		&user.ID,
		&user.Login,
		&user.PasswordHash,
		&createdAt,
		&updatedAt,
	)

	if err != nil {
		return model.User{}, fmt.Errorf("user with login %s not found: %w", login, err)
	}

	user.CreatedAt = createdAt
	user.UpdatedAt = updatedAt

	return user, nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id string) (model.User, error) {
	var user model.User
	var createdAt, updatedAt time.Time

	userUUID, err := uuid.Parse(id)
	if err != nil {
		return model.User{}, fmt.Errorf("invalid user ID: %w", err)
	}

	query := `SELECT id, login, password_hash, created_at, updated_at FROM users WHERE id = $1`

	err = r.pool.QueryRow(ctx, query, userUUID).Scan(
		&user.ID,
		&user.Login,
		&user.PasswordHash,
		&createdAt,
		&updatedAt,
	)

	if err != nil {
		return model.User{}, fmt.Errorf("user with ID %s not found: %w", id, err)
	}

	user.CreatedAt = createdAt
	user.UpdatedAt = updatedAt

	return user, nil
}

func (r *PostgresUserRepository) Exists(ctx context.Context, login string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE login = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, login).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}
	return exists, nil
}
