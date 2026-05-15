package booking

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ocenb/room-booking/internal/domain/errs"
	"github.com/ocenb/room-booking/internal/storage/transactor"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusCancelled Status = "cancelled"
)

type Booking struct {
	ID             uuid.UUID
	SlotID         uuid.UUID
	UserID         uuid.UUID
	Status         Status
	ConferenceLink *string
	CreatedAt      time.Time
}

type BookingWithSlot struct {
	Booking
	SlotStartAt time.Time
}

type Repo struct {
	tm *transactor.Manager
}

func New(tm *transactor.Manager) *Repo {
	return &Repo{tm: tm}
}

func (r *Repo) Create(ctx context.Context, id, slotID, userID uuid.UUID, conferenceLink *string) (*Booking, error) {
	q := r.tm.GetQueryEngine(ctx)

	query := `
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link)
		VALUES ($1, $2, $3, 'active', $4)
		RETURNING created_at
	`

	var createdAt time.Time
	err := q.QueryRow(ctx, query, id, slotID, userID, conferenceLink).Scan(&createdAt)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" { // unique violation
				return nil, errs.ErrSlotAlreadyBooked
			}
			if pgErr.Code == "23503" { // foreign key violation
				if pgErr.ConstraintName == "bookings_slot_id_fkey" {
					return nil, errs.ErrSlotNotFound
				}
				if pgErr.ConstraintName == "bookings_user_id_fkey" {
					return nil, errs.ErrUserNotFound
				}
			}
		}
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}

	return &Booking{
		ID:             id,
		SlotID:         slotID,
		UserID:         userID,
		Status:         StatusActive,
		ConferenceLink: conferenceLink,
		CreatedAt:      createdAt,
	}, nil
}

func (r *Repo) Cancel(ctx context.Context, id uuid.UUID) error {
	q := r.tm.GetQueryEngine(ctx)

	query := `
		UPDATE bookings
		SET status = 'cancelled'
		WHERE id = $1
	`
	cmdTag, err := q.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to cancel booking: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return errs.ErrBookingNotFound
	}
	return nil
}

func (r *Repo) UpdateConferenceLink(ctx context.Context, id uuid.UUID, link string) error {
	q := r.tm.GetQueryEngine(ctx)
	query := `
		UPDATE bookings
		SET conference_link = $1
		WHERE id = $2
	`
	cmdTag, err := q.Exec(ctx, query, link, id)
	if err != nil {
		return fmt.Errorf("failed to update conference link: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return errs.ErrBookingNotFound
	}
	return nil
}

func (r *Repo) GetByIDWithSlot(ctx context.Context, id uuid.UUID) (*BookingWithSlot, error) {
	q := r.tm.GetQueryEngine(ctx)
	query := `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at, s.start_at
		FROM bookings b
		JOIN slots s ON b.slot_id = s.id
		WHERE b.id = $1
	`
	var b BookingWithSlot
	err := q.QueryRow(ctx, query, id).Scan(&b.ID, &b.SlotID, &b.UserID,
		&b.Status, &b.ConferenceLink, &b.CreatedAt, &b.SlotStartAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrBookingNotFound
		}
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}
	return &b, nil
}

func (r *Repo) ListAll(ctx context.Context, limit, offset int) ([]Booking, int, error) {
	q := r.tm.GetQueryEngine(ctx)

	var total int
	countQuery := `SELECT count(*) FROM bookings`
	if err := q.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count bookings: %w", err)
	}

	if total == 0 {
		return []Booking{}, 0, nil
	}

	query := `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := q.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list bookings: %w", err)
	}
	defer rows.Close()

	bookings := make([]Booking, 0, limit)

	for rows.Next() {
		var b Booking
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan booking: %w", err)
		}
		bookings = append(bookings, b)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows iteration error: %w", err)
	}
	return bookings, total, nil
}

func (r *Repo) ListByUserID(ctx context.Context, userID uuid.UUID) ([]Booking, error) {
	q := r.tm.GetQueryEngine(ctx)
	query := `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		FROM bookings b
		JOIN slots s ON b.slot_id = s.id
		WHERE b.user_id = $1 
			AND s.start_at >= NOW()
		ORDER BY b.created_at DESC
  `

	rows, err := q.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list user bookings: %w", err)
	}
	defer rows.Close()

	bookings := make([]Booking, 0)
	for rows.Next() {
		var b Booking
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan booking: %w", err)
		}
		bookings = append(bookings, b)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return bookings, nil
}
