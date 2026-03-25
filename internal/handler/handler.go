package handler

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-ocenb/internal/api"
	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger/logattr"
	authrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/auth"
	bookingrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/booking"
	roomrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/room"
	schedulerepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/schedule"
	slotrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/slot"
)

func InternalError(ctx context.Context, err error) *api.InternalErrorResponse {
	logger.FromContext(ctx).Error("internal server error", logattr.Err(err))

	return &api.InternalErrorResponse{
		Error: api.InternalErrorResponseError{
			Code:    string(api.ErrorResponseErrorCodeINTERNALERROR),
			Message: "internal server error",
		},
	}
}

func ForbiddenError() api.ErrorResponseError {
	return api.ErrorResponseError{
		Code:    api.ErrorResponseErrorCodeFORBIDDEN,
		Message: errs.ErrForbidden.Error(),
	}
}

func InvalidRequestError(err error) api.ErrorResponseError {
	return api.ErrorResponseError{Code: api.ErrorResponseErrorCodeINVALIDREQUEST, Message: err.Error()}
}

type AuthService interface {
	Register(ctx context.Context, email, password string, role authrepo.Role) (*authrepo.User, error)
	Login(ctx context.Context, email, password string) (string, error)
	DummyLogin(ctx context.Context, role authrepo.Role) (string, error)
}

type RoomService interface {
	Create(ctx context.Context, name string, description *string, capacity *int) (*roomrepo.Room, error)
	List(ctx context.Context) ([]roomrepo.Room, error)
}

type ScheduleService interface {
	Create(ctx context.Context, roomID uuid.UUID, daysOfWeek []int,
		startTime, endTime string) (*schedulerepo.Schedule, error)
}

type SlotService interface {
	ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]slotrepo.Slot, error)
}

type BookingService interface {
	Create(ctx context.Context, userID, slotID uuid.UUID, createConferenceLink bool) (*bookingrepo.Booking, error)
	Cancel(ctx context.Context, userID, bookingID uuid.UUID) (*bookingrepo.Booking, error)
	ListAll(ctx context.Context, page, pageSize int) ([]bookingrepo.Booking, error)
	ListMy(ctx context.Context, userID uuid.UUID) ([]bookingrepo.Booking, error)
}

type Handler struct {
	auth     AuthService
	room     RoomService
	schedule ScheduleService
	slot     SlotService
	booking  BookingService
}

func New(auth AuthService, room RoomService, schedule ScheduleService,
	slot SlotService, booking BookingService) api.Handler {
	return &Handler{
		auth:     auth,
		room:     room,
		schedule: schedule,
		slot:     slot,
		booking:  booking,
	}
}
