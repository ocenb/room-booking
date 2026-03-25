package booking

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	bookingrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/booking"
	slotrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/slot"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type BookingServiceSuite struct {
	suite.Suite
	mockBookingRepo *MockBookingRepo
	mockSlotRepo    *MockSlotRepo
	mockConfService *MockConferenceService
	tm              *transactor.Manager
	service         *Service
}

func (s *BookingServiceSuite) SetupTest() {
	s.mockBookingRepo = NewMockBookingRepo(s.T())
	s.mockSlotRepo = NewMockSlotRepo(s.T())
	s.mockConfService = NewMockConferenceService(s.T())
	s.tm = transactor.NewMock()
	s.service = New(s.mockBookingRepo, s.mockSlotRepo, s.mockConfService, s.tm)
}

func TestBookingServiceSuite(t *testing.T) {
	suite.Run(t, new(BookingServiceSuite))
}

func (s *BookingServiceSuite) TestCreate_Success() {
	ctx := context.Background()
	userID := uuid.Must(uuid.NewV7())
	slotID := uuid.Must(uuid.NewV7())

	slot := &slotrepo.Slot{
		ID:      slotID,
		StartAt: time.Now().Add(1 * time.Hour), // Future
	}

	createdBooking := &bookingrepo.Booking{
		ID:     uuid.Must(uuid.NewV7()),
		SlotID: slotID,
		UserID: userID,
	}

	s.mockSlotRepo.On("GetByIDAndCheckActive", mock.Anything, slotID).Return(slot, nil)
	s.mockBookingRepo.On("Create", mock.Anything, mock.AnythingOfType("uuid.UUID"),
		slotID, userID, (*string)(nil)).Return(createdBooking, nil)

	res, err := s.service.Create(ctx, userID, slotID, false)

	s.Require().NoError(err)
	s.Equal(createdBooking, res)
}

func (s *BookingServiceSuite) TestCreate_SlotInPast() {
	ctx := context.Background()
	userID := uuid.Must(uuid.NewV7())
	slotID := uuid.Must(uuid.NewV7())

	slot := &slotrepo.Slot{
		ID:      slotID,
		StartAt: time.Now().Add(-1 * time.Hour), // Past
	}

	s.mockSlotRepo.On("GetByIDAndCheckActive", mock.Anything, slotID).Return(slot, nil)

	res, err := s.service.Create(ctx, userID, slotID, false)

	s.Require().ErrorIs(err, errs.ErrSlotInPast)
	s.Nil(res)
}

func (s *BookingServiceSuite) TestCreate_WithConferenceLink() {
	ctx := context.Background()
	userID := uuid.Must(uuid.NewV7())
	slotID := uuid.Must(uuid.NewV7())

	slot := &slotrepo.Slot{
		ID:      slotID,
		StartAt: time.Now().Add(1 * time.Hour),
	}

	createdBooking := &bookingrepo.Booking{
		ID:     uuid.Must(uuid.NewV7()),
		SlotID: slotID,
		UserID: userID,
	}

	s.mockSlotRepo.On("GetByIDAndCheckActive", mock.Anything, slotID).Return(slot, nil)
	s.mockBookingRepo.On("Create", mock.Anything, mock.AnythingOfType("uuid.UUID"),
		slotID, userID, (*string)(nil)).Return(createdBooking, nil)

	link := "https://conf"
	s.mockConfService.On("CreateLink", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(link, nil)
	s.mockBookingRepo.On("UpdateConferenceLink", mock.Anything, mock.AnythingOfType("uuid.UUID"), link).Return(nil)

	res, err := s.service.Create(ctx, userID, slotID, true)

	s.Require().NoError(err)
	s.NotNil(res.ConferenceLink)
	s.Equal(link, *res.ConferenceLink)
}

func (s *BookingServiceSuite) TestCancel_Success() {
	ctx := context.Background()
	userID := uuid.Must(uuid.NewV7())
	bookingID := uuid.Must(uuid.NewV7())

	booking := &bookingrepo.BookingWithSlot{
		Booking: bookingrepo.Booking{
			ID:     bookingID,
			UserID: userID,
			Status: bookingrepo.StatusActive,
		},
		SlotStartAt: time.Now().Add(1 * time.Hour), // Future
	}

	s.mockBookingRepo.On("GetByIDWithSlot", mock.Anything, bookingID).Return(booking, nil)
	s.mockBookingRepo.On("Cancel", mock.Anything, bookingID).Return(nil)

	res, err := s.service.Cancel(ctx, userID, bookingID)

	s.Require().NoError(err)
	s.Equal(bookingrepo.StatusCancelled, res.Status)
}

func (s *BookingServiceSuite) TestCancel_NotBelongToUser() {
	ctx := context.Background()
	userID := uuid.Must(uuid.NewV7())
	otherUserID := uuid.Must(uuid.NewV7())
	bookingID := uuid.Must(uuid.NewV7())

	booking := &bookingrepo.BookingWithSlot{
		Booking: bookingrepo.Booking{
			ID:     bookingID,
			UserID: otherUserID,
			Status: bookingrepo.StatusActive,
		},
	}

	s.mockBookingRepo.On("GetByIDWithSlot", mock.Anything, bookingID).Return(booking, nil)

	res, err := s.service.Cancel(ctx, userID, bookingID)

	s.Require().ErrorIs(err, errs.ErrBookingNotBelongToUser)
	s.Nil(res)
}

func (s *BookingServiceSuite) TestCancel_AlreadyCancelled() {
	ctx := context.Background()
	userID := uuid.Must(uuid.NewV7())
	bookingID := uuid.Must(uuid.NewV7())

	booking := &bookingrepo.BookingWithSlot{
		Booking: bookingrepo.Booking{
			ID:     bookingID,
			UserID: userID,
			Status: bookingrepo.StatusCancelled,
		},
	}

	s.mockBookingRepo.On("GetByIDWithSlot", mock.Anything, bookingID).Return(booking, nil)

	res, err := s.service.Cancel(ctx, userID, bookingID)

	s.Require().NoError(err)
	s.Equal(bookingrepo.StatusCancelled, res.Status)
}

func (s *BookingServiceSuite) TestCancel_SlotInPast() {
	ctx := context.Background()
	userID := uuid.Must(uuid.NewV7())
	bookingID := uuid.Must(uuid.NewV7())

	booking := &bookingrepo.BookingWithSlot{
		Booking: bookingrepo.Booking{
			ID:     bookingID,
			UserID: userID,
			Status: bookingrepo.StatusActive,
		},
		SlotStartAt: time.Now().Add(-1 * time.Hour), // Past
	}

	s.mockBookingRepo.On("GetByIDWithSlot", mock.Anything, bookingID).Return(booking, nil)

	res, err := s.service.Cancel(ctx, userID, bookingID)

	s.Require().ErrorIs(err, errs.ErrSlotInPast)
	s.Nil(res)
}

func (s *BookingServiceSuite) TestListAll_Success() {
	ctx := context.Background()
	expected := []bookingrepo.Booking{{ID: uuid.Must(uuid.NewV7())}}

	s.mockBookingRepo.On("ListAll", mock.Anything, 20, 0).Return(expected, nil)

	res, err := s.service.ListAll(ctx, 1, 20)

	s.Require().NoError(err)
	s.Equal(expected, res)
}

func (s *BookingServiceSuite) TestListAll_Error() {
	ctx := context.Background()

	s.mockBookingRepo.On("ListAll", mock.Anything, 20, 0).Return(nil, errors.New("db error"))

	res, err := s.service.ListAll(ctx, 1, 20)

	s.Require().Error(err)
	s.Nil(res)
}

func (s *BookingServiceSuite) TestListMy_Success() {
	ctx := context.Background()
	userID := uuid.Must(uuid.NewV7())
	expected := []bookingrepo.Booking{{ID: uuid.Must(uuid.NewV7())}}

	s.mockBookingRepo.On("ListByUserID", mock.Anything, userID).Return(expected, nil)

	res, err := s.service.ListMy(ctx, userID)

	s.Require().NoError(err)
	s.Equal(expected, res)
}

func (s *BookingServiceSuite) TestListMy_Error() {
	ctx := context.Background()
	userID := uuid.Must(uuid.NewV7())

	s.mockBookingRepo.On("ListByUserID", mock.Anything, userID).Return(nil, errors.New("db error"))

	res, err := s.service.ListMy(ctx, userID)

	s.Require().Error(err)
	s.Nil(res)
}
