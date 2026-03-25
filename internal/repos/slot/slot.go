package slot

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Slot struct {
	ID      uuid.UUID
	RoomID  uuid.UUID
	StartAt time.Time
	EndAt   time.Time
}

type Repo struct {
	tm *transactor.Manager
}

func New(tm *transactor.Manager) *Repo {
	return &Repo{tm: tm}
}

func (r *Repo) BulkCreate(ctx context.Context, slots []Slot) error {
	if len(slots) == 0 {
		return nil
	}

	q := r.tm.GetQueryEngine(ctx)

	query := `
		INSERT INTO slots (id, room_id, start_at, end_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (room_id, start_at) DO NOTHING
	`

	b := &pgx.Batch{}
	for _, s := range slots {
		b.Queue(query, s.ID, s.RoomID, s.StartAt, s.EndAt)
	}

	br := q.SendBatch(ctx, b)
	if err := br.Close(); err != nil {
		return fmt.Errorf("failed to bulk create slots: %w", err)
	}

	return nil
}

func (r *Repo) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]Slot, error) {
	q := r.tm.GetQueryEngine(ctx)

	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	query := `
		SELECT s.id, s.room_id, s.start_at, s.end_at
		FROM slots s
		LEFT JOIN bookings b ON s.id = b.slot_id AND b.status = 'active'
		WHERE s.room_id = $1 
		  AND s.start_at >= $2 
		  AND s.start_at < $3
		  AND b.id IS NULL
		ORDER BY s.start_at ASC
	`

	rows, err := q.Query(ctx, query, roomID, startOfDay, endOfDay)
	if err != nil {
		return nil, fmt.Errorf("failed to query slots: %w", err)
	}
	defer rows.Close()

	var slots []Slot
	for rows.Next() {
		var s Slot
		if err := rows.Scan(&s.ID, &s.RoomID, &s.StartAt, &s.EndAt); err != nil {
			return nil, fmt.Errorf("failed to scan slot: %w", err)
		}
		slots = append(slots, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	if len(slots) == 0 {
		var exists bool
		checkQuery := `SELECT EXISTS(SELECT 1 FROM rooms WHERE id = $1)`
		if err := q.QueryRow(ctx, checkQuery, roomID).Scan(&exists); err != nil {
			return nil, fmt.Errorf("failed to check room existence: %w", err)
		}
		if !exists {
			return nil, errs.ErrRoomNotFound
		}
	}

	return slots, nil
}

func (r *Repo) GetByIDAndCheckActive(ctx context.Context, id uuid.UUID) (*Slot, error) {
	q := r.tm.GetQueryEngine(ctx)
	query := `
		SELECT s.id, s.room_id, s.start_at, s.end_at, b.id IS NOT NULL
		FROM slots s
		LEFT JOIN bookings b ON s.id = b.slot_id AND b.status = 'active'
		WHERE s.id = $1
	`
	var s Slot
	var isBooked bool
	err := q.QueryRow(ctx, query, id).Scan(&s.ID, &s.RoomID, &s.StartAt, &s.EndAt, &isBooked)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrSlotNotFound
		}
		return nil, fmt.Errorf("failed to get slot by ID: %w", err)
	}

	if isBooked {
		return nil, errs.ErrSlotAlreadyBooked
	}

	return &s, nil
}
