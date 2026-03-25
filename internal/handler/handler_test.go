package handler

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-ocenb/internal/api"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger"
	authrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/auth"
	bookingrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/booking"
	roomrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/room"
	schedulerepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/schedule"
	slotrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/slot"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

func ctxWithUser(userID uuid.UUID, role authrepo.Role) context.Context {
	ctx := context.Background()
	ctx = context.WithValue(ctx, userIDKey, userID)
	ctx = context.WithValue(ctx, roleKey, role)
	ctx = logger.IntoContext(ctx, logger.NewDiscard())
	return ctx
}

type HandlerSuite struct {
	suite.Suite
	authSvc     *MockAuthService
	roomSvc     *MockRoomService
	scheduleSvc *MockScheduleService
	slotSvc     *MockSlotService
	bookingSvc  *MockBookingService
	handler     *Handler
}

func (s *HandlerSuite) SetupTest() {
	s.authSvc = NewMockAuthService(s.T())
	s.roomSvc = NewMockRoomService(s.T())
	s.scheduleSvc = NewMockScheduleService(s.T())
	s.slotSvc = NewMockSlotService(s.T())
	s.bookingSvc = NewMockBookingService(s.T())
	s.handler = New(s.authSvc, s.roomSvc, s.scheduleSvc, s.slotSvc, s.bookingSvc).(*Handler)
}

func TestHandlerSuite(t *testing.T) {
	suite.Run(t, new(HandlerSuite))
}

// =================== InfoGet ===================

func (s *HandlerSuite) TestInfoGet_Success() {
	ctx := context.Background()
	res, err := s.handler.InfoGet(ctx)
	s.Require().NoError(err)
	s.NotNil(res.Data)
}

// =================== DummyLoginPost ===================

func (s *HandlerSuite) TestDummyLoginPost_Success() {
	ctx := ctxWithUser(uuid.Nil, "")
	s.authSvc.On("DummyLogin", mock.Anything, authrepo.RoleUser).Return("jwt-token", nil)

	res, err := s.handler.DummyLoginPost(ctx, &api.DummyLoginPostReq{Role: api.DummyLoginPostReqRoleUser})
	s.Require().NoError(err)
	token, ok := res.(*api.Token)
	s.True(ok)
	s.Equal("jwt-token", token.Token)
}

// =================== LoginPost ===================

func (s *HandlerSuite) TestLoginPost_Success() {
	ctx := ctxWithUser(uuid.Nil, "")
	s.authSvc.On("Login", mock.Anything, "a@b.com", "pass").Return("tok", nil)

	res, err := s.handler.LoginPost(ctx, &api.LoginPostReq{Email: "a@b.com", Password: "pass"})
	s.Require().NoError(err)
	token, ok := res.(*api.Token)
	s.True(ok)
	s.Equal("tok", token.Token)
}

// =================== RegisterPost ===================

func (s *HandlerSuite) TestRegisterPost_Success() {
	ctx := ctxWithUser(uuid.Nil, "")
	user := &authrepo.User{ID: uuid.Must(uuid.NewV7()), Email: "a@b.com", Role: authrepo.RoleUser}
	s.authSvc.On("Register", mock.Anything, "a@b.com", "pass", authrepo.RoleUser).Return(user, nil)

	res, err := s.handler.RegisterPost(ctx, &api.RegisterPostReq{
		Email: "a@b.com", Password: "pass", Role: api.RegisterPostReqRoleUser,
	})
	s.Require().NoError(err)
	_, ok := res.(*api.RegisterPostCreated)
	s.True(ok)
}

// =================== RoomsCreatePost ===================

func (s *HandlerSuite) TestRoomsCreatePost_Success() {
	userID := uuid.Must(uuid.NewV7())
	ctx := ctxWithUser(userID, authrepo.RoleAdmin)
	room := &roomrepo.Room{ID: uuid.Must(uuid.NewV7()), Name: "Rm"}
	s.roomSvc.On("Create", mock.Anything, "Rm", (*string)(nil), (*int)(nil)).Return(room, nil)

	res, err := s.handler.RoomsCreatePost(ctx, &api.RoomsCreatePostReq{Name: "Rm"})
	s.Require().NoError(err)
	_, ok := res.(*api.RoomsCreatePostCreated)
	s.True(ok)
}

// =================== RoomsListGet ===================

func (s *HandlerSuite) TestRoomsListGet_Success() {
	ctx := ctxWithUser(uuid.Must(uuid.NewV7()), authrepo.RoleUser)
	rooms := []roomrepo.Room{{ID: uuid.Must(uuid.NewV7()), Name: "Room1"}}
	s.roomSvc.On("List", mock.Anything).Return(rooms, nil)

	res, err := s.handler.RoomsListGet(ctx)
	s.Require().NoError(err)
	_, ok := res.(*api.RoomsListGetOK)
	s.True(ok)
}

// =================== ScheduleCreate ===================

func (s *HandlerSuite) TestScheduleCreate_Success() {
	roomID := uuid.Must(uuid.NewV7())
	ctx := ctxWithUser(uuid.Must(uuid.NewV7()), authrepo.RoleAdmin)
	sched := &schedulerepo.Schedule{RoomID: roomID, DaysOfWeek: []int{1, 2, 3}}
	s.scheduleSvc.On("Create", mock.Anything, roomID, []int{1, 2, 3}, "09:00", "18:00").Return(sched, nil)

	res, err := s.handler.RoomsRoomIdScheduleCreatePost(ctx, &api.Schedule{
		RoomId: roomID, DaysOfWeek: []int{1, 2, 3}, StartTime: "09:00", EndTime: "18:00",
	}, api.RoomsRoomIdScheduleCreatePostParams{RoomId: roomID})
	s.Require().NoError(err)
	_, ok := res.(*api.RoomsRoomIdScheduleCreatePostCreated)
	s.True(ok)
}

// =================== SlotsListGet ===================

func (s *HandlerSuite) TestSlotsListGet_Success() {
	roomID := uuid.Must(uuid.NewV7())
	date := time.Date(2025, 3, 25, 0, 0, 0, 0, time.UTC)
	ctx := ctxWithUser(uuid.Must(uuid.NewV7()), authrepo.RoleUser)
	slots := []slotrepo.Slot{{ID: uuid.Must(uuid.NewV7()), RoomID: roomID, StartAt: date, EndAt: date.Add(30 * time.Minute)}}
	s.slotSvc.On("ListAvailable", mock.Anything, roomID, date).Return(slots, nil)

	res, err := s.handler.RoomsRoomIdSlotsListGet(ctx, api.RoomsRoomIdSlotsListGetParams{RoomId: roomID, Date: date})
	s.Require().NoError(err)
	_, ok := res.(*api.RoomsRoomIdSlotsListGetOK)
	s.True(ok)
}

// =================== BookingsCreatePost ===================

func (s *HandlerSuite) TestBookingsCreatePost_Success() {
	userID := uuid.Must(uuid.NewV7())
	slotID := uuid.Must(uuid.NewV7())
	ctx := ctxWithUser(userID, authrepo.RoleUser)
	booking := &bookingrepo.Booking{ID: uuid.Must(uuid.NewV7()), SlotID: slotID, UserID: userID, Status: bookingrepo.StatusActive}
	s.bookingSvc.On("Create", mock.Anything, userID, slotID, false).Return(booking, nil)

	res, err := s.handler.BookingsCreatePost(ctx, &api.BookingsCreatePostReq{SlotId: slotID})
	s.Require().NoError(err)
	_, ok := res.(*api.BookingsCreatePostCreated)
	s.True(ok)
}

// =================== BookingsListGet ===================

func (s *HandlerSuite) TestBookingsListGet_Success() {
	ctx := ctxWithUser(uuid.Must(uuid.NewV7()), authrepo.RoleAdmin)
	bookings := []bookingrepo.Booking{{ID: uuid.Must(uuid.NewV7()), Status: bookingrepo.StatusActive}}
	s.bookingSvc.On("ListAll", mock.Anything, 1, 20).Return(bookings, nil)

	res, err := s.handler.BookingsListGet(ctx, api.BookingsListGetParams{})
	s.Require().NoError(err)
	_, ok := res.(*api.BookingsListGetOK)
	s.True(ok)
}

// =================== BookingsMyGet ===================

func (s *HandlerSuite) TestBookingsMyGet_Success() {
	userID := uuid.Must(uuid.NewV7())
	ctx := ctxWithUser(userID, authrepo.RoleUser)
	bookings := []bookingrepo.Booking{{ID: uuid.Must(uuid.NewV7()), Status: bookingrepo.StatusActive}}
	s.bookingSvc.On("ListMy", mock.Anything, userID).Return(bookings, nil)

	res, err := s.handler.BookingsMyGet(ctx)
	s.Require().NoError(err)
	_, ok := res.(*api.BookingsMyGetOK)
	s.True(ok)
}

// =================== BookingsBookingIdCancelPost ===================

func (s *HandlerSuite) TestBookingCancel_Success() {
	userID := uuid.Must(uuid.NewV7())
	bookingID := uuid.Must(uuid.NewV7())
	ctx := ctxWithUser(userID, authrepo.RoleUser)
	booking := &bookingrepo.Booking{ID: bookingID, UserID: userID, Status: bookingrepo.StatusCancelled}
	s.bookingSvc.On("Cancel", mock.Anything, userID, bookingID).Return(booking, nil)

	res, err := s.handler.BookingsBookingIdCancelPost(ctx, api.BookingsBookingIdCancelPostParams{BookingId: bookingID})
	s.Require().NoError(err)
	_, ok := res.(*api.BookingsBookingIdCancelPostOK)
	s.True(ok)
}

// =================== Helper functions ===================

func TestTimeToMinutes(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{"valid_09_00", "09:00", 540, false},
		{"valid_18_00", "18:00", 1080, false},
		{"valid_00_00", "00:00", 0, false},
		{"valid_23_59", "23:59", 1439, false},
		{"invalid_format", "invalid", 0, true},
		{"invalid_hours", "ab:00", 0, true},
		{"invalid_minutes", "09:ab", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := timeToMinutes(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("timeToMinutes(%q) expected error", tt.input)
				}
				return
			}
			if err != nil {
				t.Errorf("timeToMinutes(%q) unexpected error: %v", tt.input, err)
				return
			}
			if got != tt.want {
				t.Errorf("timeToMinutes(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

// =================== mapBookingToAPI ===================

func TestMapBookingToAPI(t *testing.T) {
	b := bookingrepo.Booking{
		ID:     uuid.Must(uuid.NewV7()),
		SlotID: uuid.Must(uuid.NewV7()),
		UserID: uuid.Must(uuid.NewV7()),
		Status: bookingrepo.StatusActive,
	}
	result, err := mapBookingToAPI(b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != b.ID {
		t.Errorf("ID mismatch")
	}
}

func TestMapBookingToAPI_WithLink(t *testing.T) {
	link := "https://meet.example.com/123"
	b := bookingrepo.Booking{
		ID:             uuid.Must(uuid.NewV7()),
		SlotID:         uuid.Must(uuid.NewV7()),
		UserID:         uuid.Must(uuid.NewV7()),
		Status:         bookingrepo.StatusActive,
		ConferenceLink: &link,
	}
	result, err := mapBookingToAPI(b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.ConferenceLink.Set {
		t.Errorf("ConferenceLink should be set")
	}
}

// =================== mapRoomToAPI ===================

func TestMapRoomToAPI(t *testing.T) {
	rm := roomrepo.Room{ID: uuid.Must(uuid.NewV7()), Name: "Room"}
	result := mapRoomToAPI(rm)
	if result.Name != "Room" {
		t.Errorf("Name mismatch")
	}
	if !result.Description.Null {
		t.Errorf("Description should be null")
	}
	if !result.Capacity.Null {
		t.Errorf("Capacity should be null")
	}
}

func TestMapRoomToAPI_WithFields(t *testing.T) {
	desc := "A room"
	cap := 10
	rm := roomrepo.Room{ID: uuid.Must(uuid.NewV7()), Name: "Room", Description: &desc, Capacity: &cap}
	result := mapRoomToAPI(rm)
	if result.Description.Value != desc {
		t.Errorf("Description mismatch")
	}
	if result.Capacity.Value != cap {
		t.Errorf("Capacity mismatch")
	}
}

// =================== getUserIDAndRole ===================

func TestGetUserIDAndRole_Success(t *testing.T) {
	uid := uuid.Must(uuid.NewV7())
	ctx := context.WithValue(context.Background(), userIDKey, uid)
	ctx = context.WithValue(ctx, roleKey, authrepo.RoleUser)
	id, role, err := getUserIDAndRole(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if id != uid {
		t.Error("ID mismatch")
	}
	if role != authrepo.RoleUser {
		t.Error("role mismatch")
	}
}

func TestGetUserIDAndRole_MissingUserID(t *testing.T) {
	ctx := context.Background()
	_, _, err := getUserIDAndRole(ctx)
	if err == nil {
		t.Error("expected error")
	}
}

func TestGetUserIDAndRole_MissingRole(t *testing.T) {
	uid := uuid.Must(uuid.NewV7())
	ctx := context.WithValue(context.Background(), userIDKey, uid)
	_, _, err := getUserIDAndRole(ctx)
	if err == nil {
		t.Error("expected error")
	}
}

// =================== InternalError / ForbiddenError / InvalidRequestError ===================

func TestHelperFunctions(t *testing.T) {
	ctx := logger.IntoContext(context.Background(), logger.NewDiscard())

	ie := InternalError(ctx, errors.New("test"))
	if ie == nil {
		t.Error("InternalError should not be nil")
	}

	fe := ForbiddenError()
	if fe.Code != api.ErrorResponseErrorCodeFORBIDDEN {
		t.Error("ForbiddenError code wrong")
	}

	ire := InvalidRequestError(errors.New("bad input"))
	if ire.Code != api.ErrorResponseErrorCodeINVALIDREQUEST {
		t.Error("InvalidRequestError code wrong")
	}
}
