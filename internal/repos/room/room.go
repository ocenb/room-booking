package room

import (
	"context"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
	"github.com/google/uuid"
)

type Room struct {
	ID          uuid.UUID
	Name        string
	Description *string
	Capacity    *int
	CreatedAt   time.Time
}

type Repo struct {
	tm *transactor.Manager
}

func New(tm *transactor.Manager) *Repo {
	return &Repo{tm: tm}
}

func (r *Repo) Create(ctx context.Context, name string, description *string, capacity *int) (*Room, error) {
	q := r.tm.GetQueryEngine(ctx)

	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("RoomRepo.Create: failed to generate id: %w", err)
	}
	query := `
		INSERT INTO rooms (id, name, description, capacity)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`

	var createdAt time.Time
	err = q.QueryRow(ctx, query, id, name, description, capacity).Scan(&createdAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create room: %w", err)
	}

	return &Room{
		ID:          id,
		Name:        name,
		Description: description,
		Capacity:    capacity,
		CreatedAt:   createdAt,
	}, nil
}

func (r *Repo) List(ctx context.Context) ([]Room, error) {
	q := r.tm.GetQueryEngine(ctx)

	query := `
		SELECT id, name, description, capacity, created_at
		FROM rooms
		ORDER BY created_at DESC
	`

	rows, err := q.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query rooms: %w", err)
	}
	defer rows.Close()

	var rooms []Room
	for rows.Next() {
		var rm Room
		if err := rows.Scan(&rm.ID, &rm.Name, &rm.Description, &rm.Capacity, &rm.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan room: %w", err)
		}
		rooms = append(rooms, rm)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return rooms, nil
}
