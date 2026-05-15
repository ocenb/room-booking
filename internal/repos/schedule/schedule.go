package schedule

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ocenb/room-booking/internal/domain/errs"
	"github.com/ocenb/room-booking/internal/storage/transactor"
)

type Schedule struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	DaysOfWeek []int
	StartTime  time.Time
	EndTime    time.Time
}

type Repo struct {
	tm *transactor.Manager
}

func New(tm *transactor.Manager) *Repo {
	return &Repo{tm: tm}
}

func (r *Repo) Create(ctx context.Context, roomID uuid.UUID, daysOfWeek []int,
	startTime, endTime time.Time) (*Schedule, error) {
	q := r.tm.GetQueryEngine(ctx)

	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("ScheduleRepo.Create: failed to generate id: %w", err)
	}
	query := `
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err = q.Exec(ctx, query, id, roomID, daysOfWeek, startTime, endTime)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" { // unique violation for room_id
				return nil, errs.ErrScheduleExists
			}
			if pgErr.Code == "23503" { // foreign key violation for room_id
				return nil, errs.ErrRoomNotFound
			}
		}
		return nil, fmt.Errorf("failed to create schedule: %w", err)
	}

	return &Schedule{
		ID:         id,
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}, nil
}

func (r *Repo) ListAll(ctx context.Context) ([]Schedule, error) {
	q := r.tm.GetQueryEngine(ctx)

	query := `SELECT id, room_id, days_of_week, start_time, end_time FROM schedules`

	rows, err := q.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list schedules: %w", err)
	}
	defer rows.Close()

	var schedules []Schedule
	for rows.Next() {
		var s Schedule
		if err := rows.Scan(&s.ID, &s.RoomID, &s.DaysOfWeek, &s.StartTime, &s.EndTime); err != nil {
			return nil, fmt.Errorf("failed to scan schedule: %w", err)
		}
		schedules = append(schedules, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return schedules, nil
}

func (r *Repo) ListPaginated(ctx context.Context, limit, offset int) ([]Schedule, error) {
	q := r.tm.GetQueryEngine(ctx)

	query := `SELECT id, room_id, days_of_week, start_time, end_time FROM schedules ORDER BY id LIMIT $1 OFFSET $2`

	rows, err := q.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list schedules: %w", err)
	}
	defer rows.Close()

	var schedules []Schedule
	for rows.Next() {
		var s Schedule
		if err := rows.Scan(&s.ID, &s.RoomID, &s.DaysOfWeek, &s.StartTime, &s.EndTime); err != nil {
			return nil, fmt.Errorf("failed to scan schedule: %w", err)
		}
		schedules = append(schedules, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return schedules, nil
}
