package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Role         Role
	CreatedAt    time.Time
}

type Repo struct {
	tm *transactor.Manager
}

func New(tm *transactor.Manager) *Repo {
	return &Repo{tm: tm}
}

func (r *Repo) CreateUser(ctx context.Context, email, passwordHash string, role Role) (*User, error) {
	q := r.tm.GetQueryEngine(ctx)

	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("AuthRepo.CreateUser: failed to generate id: %w", err)
	}
	query := `
		INSERT INTO users (id, email, password_hash, role)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`

	var createdAt time.Time
	err = q.QueryRow(ctx, query, id, email, passwordHash, role).Scan(&createdAt)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" { // unique_violation for email
				return nil, errs.ErrEmailAlreadyExists
			}
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &User{
		ID:           id,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
		CreatedAt:    createdAt,
	}, nil
}

func (r *Repo) GetByEmail(ctx context.Context, email string) (*User, error) {
	q := r.tm.GetQueryEngine(ctx)

	query := `
		SELECT id, email, password_hash, role, created_at
		FROM users
		WHERE email = $1
	`

	var u User
	err := q.QueryRow(ctx, query, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return &u, nil
}

func (r *Repo) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	q := r.tm.GetQueryEngine(ctx)

	query := `
		SELECT id, email, password_hash, role, created_at
		FROM users
		WHERE id = $1
	`

	var u User
	err := q.QueryRow(ctx, query, id).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	return &u, nil
}

func (r *Repo) CreateSession(ctx context.Context, sessionID uuid.UUID, userID uuid.UUID, expiresAt time.Time) error {
	q := r.tm.GetQueryEngine(ctx)
	query := `
		INSERT INTO sessions (id, user_id, expires_at)
		VALUES ($1, $2, $3)
	`
	_, err := q.Exec(ctx, query, sessionID, userID, expiresAt)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23503" { // foreign key violation for user_id
				return errs.ErrUserNotFound
			}
		}
		return fmt.Errorf("failed to create session: %w", err)
	}
	return nil
}

func (r *Repo) CheckSessionExists(ctx context.Context, sessionID uuid.UUID) (bool, error) {
	q := r.tm.GetQueryEngine(ctx)
	query := `
		SELECT EXISTS(
			SELECT 1 FROM sessions
			WHERE id = $1 AND expires_at > NOW()
		)
	`
	var exists bool
	err := q.QueryRow(ctx, query, sessionID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check session: %w", err)
	}
	return exists, nil
}
