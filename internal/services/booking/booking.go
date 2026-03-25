package booking

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger/logattr"
	bookingrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/booking"
	slotrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/slot"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
	"github.com/google/uuid"
)

type BookingRepo interface {
	Create(ctx context.Context, id, slotID, userID uuid.UUID, conferenceLink *string) (*bookingrepo.Booking, error)
	Cancel(ctx context.Context, id uuid.UUID) error
	GetByIDWithSlot(ctx context.Context, id uuid.UUID) (*bookingrepo.BookingWithSlot, error)
	ListAll(ctx context.Context, limit, offset int) ([]bookingrepo.Booking, error)
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]bookingrepo.Booking, error)
	UpdateConferenceLink(ctx context.Context, id uuid.UUID, link string) error
}

type SlotRepo interface {
	GetByIDAndCheckActive(ctx context.Context, id uuid.UUID) (*slotrepo.Slot, error)
}

type ConferenceService interface {
	CreateLink(ctx context.Context, bookingID uuid.UUID) (string, error)
}

type Service struct {
	bookingRepo BookingRepo
	slotRepo    SlotRepo
	confService ConferenceService
	tm          *transactor.Manager
}

func New(bookingRepo BookingRepo, slotRepo SlotRepo, confService ConferenceService, tm *transactor.Manager) *Service {
	return &Service{
		bookingRepo: bookingRepo,
		slotRepo:    slotRepo,
		confService: confService,
		tm:          tm,
	}
}

func (s *Service) Create(ctx context.Context, userID, slotID uuid.UUID,
	createConference bool) (*bookingrepo.Booking, error) {
	var booking *bookingrepo.Booking
	err := s.tm.Run(ctx, func(ctxTx context.Context) error {
		slot, err := s.slotRepo.GetByIDAndCheckActive(ctxTx, slotID)
		if err != nil {
			return err
		}

		if slot.StartAt.Before(time.Now().UTC()) {
			return errs.ErrSlotInPast
		}

		bookingID, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("BookingService.Create: failed to generate booking id: %w", err)
		}

		booking, err = s.bookingRepo.Create(ctxTx, bookingID, slotID, userID, nil)
		if err != nil {
			return err
		}

		if createConference {
			link, confErr := s.confService.CreateLink(ctxTx, bookingID)
			if confErr == nil {
				updateErr := s.bookingRepo.UpdateConferenceLink(ctxTx, bookingID, link)
				if updateErr != nil {
					logger.FromContext(ctxTx).Error(
						"BookingService.Create: failed to update conference link in booking",
						slog.String("booking_id", bookingID.String()), logattr.Err(updateErr))
				} else {
					booking.ConferenceLink = &link
				}
			} else {
				logger.FromContext(ctxTx).Error("BookingService.Create: conference service failed to create link",
					slog.String("booking_id", bookingID.String()), logattr.Err(confErr))
			}
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("BookingService.Create: %w", err)
	}

	return booking, nil
}

func (s *Service) Cancel(ctx context.Context, userID, bookingID uuid.UUID) (*bookingrepo.Booking, error) {
	var bookingWithSlot *bookingrepo.BookingWithSlot
	err := s.tm.Run(ctx, func(ctxTx context.Context) error {
		var err error
		bookingWithSlot, err = s.bookingRepo.GetByIDWithSlot(ctxTx, bookingID)
		if err != nil {
			return err
		}

		if bookingWithSlot.UserID != userID {
			return errs.ErrBookingNotBelongToUser
		}

		if bookingWithSlot.Status == bookingrepo.StatusCancelled {
			return nil
		}

		if bookingWithSlot.SlotStartAt.Before(time.Now().UTC()) {
			return errs.ErrSlotInPast
		}

		err = s.bookingRepo.Cancel(ctxTx, bookingID)
		if err != nil {
			return err
		}

		bookingWithSlot.Status = bookingrepo.StatusCancelled
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("BookingService.Cancel: %w", err)
	}
	return &bookingrepo.Booking{
		ID:             bookingWithSlot.ID,
		SlotID:         bookingWithSlot.SlotID,
		UserID:         bookingWithSlot.UserID,
		Status:         bookingWithSlot.Status,
		ConferenceLink: bookingWithSlot.ConferenceLink,
		CreatedAt:      bookingWithSlot.CreatedAt,
	}, nil
}

func (s *Service) ListAll(ctx context.Context, page, pageSize int) ([]bookingrepo.Booking, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	bookings, err := s.bookingRepo.ListAll(ctx, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("BookingService.ListAll: %w", err)
	}
	return bookings, nil
}

func (s *Service) ListMy(ctx context.Context, userID uuid.UUID) ([]bookingrepo.Booking, error) {
	bookings, err := s.bookingRepo.ListByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("BookingService.ListMy: %w", err)
	}
	return bookings, nil
}
