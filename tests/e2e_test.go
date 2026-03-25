package tests

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-ocenb/internal/api"
	"github.com/stretchr/testify/require"
)

type authSource struct {
	token string
}

func (a *authSource) BearerAuth(ctx context.Context, operationName api.OperationName) (api.BearerAuth, error) {
	return api.BearerAuth{Token: a.token}, nil
}

func setupClients(t *testing.T) (*api.Client, *api.Client, *api.Client) {
	apiURL := os.Getenv("API_URL")
	if apiURL == "" {
		apiURL = "http://localhost:9080"
	}

	ctx := context.Background()
	noAuthClient, err := api.NewClient(apiURL, &authSource{}, api.WithClient(http.DefaultClient))
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		_, err := noAuthClient.InfoGet(ctx)
		return err == nil
	}, 10*time.Second, 500*time.Millisecond, "Server not ready")

	// Admin Login
	adminLoginRes, err := noAuthClient.DummyLoginPost(ctx, &api.DummyLoginPostReq{Role: api.DummyLoginPostReqRoleAdmin})
	require.NoError(t, err)
	require.IsType(t, &api.Token{}, adminLoginRes, "Expected *api.Token from Admin Login")
	adminToken := adminLoginRes.(*api.Token)

	// User Login
	userLoginRes, err := noAuthClient.DummyLoginPost(ctx, &api.DummyLoginPostReq{Role: api.DummyLoginPostReqRoleUser})
	require.NoError(t, err)
	require.IsType(t, &api.Token{}, userLoginRes, "Expected *api.Token from User Login")
	userToken := userLoginRes.(*api.Token)

	adminClient, err := api.NewClient(apiURL, &authSource{token: adminToken.Token}, api.WithClient(http.DefaultClient))
	require.NoError(t, err)

	userClient, err := api.NewClient(apiURL, &authSource{token: userToken.Token}, api.WithClient(http.DefaultClient))
	require.NoError(t, err)

	return noAuthClient, adminClient, userClient
}

func TestE2E_FullFlow(t *testing.T) {
	noAuthClient, adminClient, userClient := setupClients(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 1. Health check
	info, err := noAuthClient.InfoGet(ctx)
	require.NoError(t, err)
	require.IsType(t, api.InfoGetOK{}, info)

	// 2. Admin Creates Room
	roomReq := &api.RoomsCreatePostReq{
		Name:        "Conference Room A",
		Description: api.NewOptNilString("Large conference room"),
		Capacity:    api.NewOptNilInt(10),
	}
	roomRes, err := adminClient.RoomsCreatePost(ctx, roomReq)
	require.NoError(t, err)
	require.IsType(t, &api.RoomsCreatePostCreated{}, roomRes)
	createdRoomRes := roomRes.(*api.RoomsCreatePostCreated)
	room := createdRoomRes.Room.Value
	require.NotEmpty(t, room.ID)

	// 3. Admin Creates Schedule
	scheduleReq := &api.Schedule{
		RoomId:     room.ID,
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  "00:00",
		EndTime:    "23:30",
	}
	scheduleRes, err := adminClient.RoomsRoomIdScheduleCreatePost(ctx, scheduleReq,
		api.RoomsRoomIdScheduleCreatePostParams{RoomId: room.ID})
	require.NoError(t, err)
	require.IsType(t, &api.RoomsRoomIdScheduleCreatePostCreated{}, scheduleRes, "Expected Created, got %T", scheduleRes)
	createdScheduleRes := scheduleRes.(*api.RoomsRoomIdScheduleCreatePostCreated)
	require.Equal(t, scheduleReq.StartTime, createdScheduleRes.Schedule.Value.StartTime)

	// 4. User Lists Slots
	// Use today's date
	targetDate := time.Now()
	slotsRes, err := userClient.RoomsRoomIdSlotsListGet(ctx, api.RoomsRoomIdSlotsListGetParams{
		RoomId: room.ID,
		Date:   targetDate,
	})
	require.NoError(t, err)
	require.IsType(t, &api.RoomsRoomIdSlotsListGetOK{}, slotsRes)
	slotsList := slotsRes.(*api.RoomsRoomIdSlotsListGetOK)
	require.NotEmpty(t, slotsList.Slots)

	var slotToBook api.Slot
	found := false
	for _, s := range slotsList.Slots {
		if s.Start.After(time.Now()) {
			slotToBook = s
			found = true
			break
		}
	}
	// If all slots today are in the past, get slots for tomorrow
	if !found {
		targetDate = time.Now().Add(24 * time.Hour)
		slotsRes, err = userClient.RoomsRoomIdSlotsListGet(ctx, api.RoomsRoomIdSlotsListGetParams{
			RoomId: room.ID,
			Date:   targetDate,
		})
		require.NoError(t, err)
		require.IsType(t, &api.RoomsRoomIdSlotsListGetOK{}, slotsRes)
		slotsList = slotsRes.(*api.RoomsRoomIdSlotsListGetOK)
		require.NotEmpty(t, slotsList.Slots)
		slotToBook = slotsList.Slots[0]
	}

	// 5. User Creates Booking
	bookingReq := &api.BookingsCreatePostReq{
		SlotId: slotToBook.ID,
	}
	bookingRes, err := userClient.BookingsCreatePost(ctx, bookingReq)
	require.NoError(t, err)
	require.IsType(t, &api.BookingsCreatePostCreated{}, bookingRes)
	createdBookingRes := bookingRes.(*api.BookingsCreatePostCreated)
	require.Equal(t, slotToBook.ID, createdBookingRes.Booking.Value.SlotId)
	require.Equal(t, api.BookingStatusActive, createdBookingRes.Booking.Value.Status)
}

func TestE2E_CancelBooking(t *testing.T) {
	_, adminClient, userClient := setupClients(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 1. Admin Creates Room
	roomReq := &api.RoomsCreatePostReq{
		Name: "Cancel Test Room",
	}
	roomRes, err := adminClient.RoomsCreatePost(ctx, roomReq)
	require.NoError(t, err)
	require.IsType(t, &api.RoomsCreatePostCreated{}, roomRes)
	createdRoomRes := roomRes.(*api.RoomsCreatePostCreated)
	room := createdRoomRes.Room.Value

	// 2. Admin Creates Schedule
	scheduleReq := &api.Schedule{
		RoomId:     room.ID,
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  "00:00",
		EndTime:    "23:30",
	}
	scheduleRes, err := adminClient.RoomsRoomIdScheduleCreatePost(ctx, scheduleReq,
		api.RoomsRoomIdScheduleCreatePostParams{RoomId: room.ID})
	require.NoError(t, err)
	require.IsType(t, &api.RoomsRoomIdScheduleCreatePostCreated{}, scheduleRes, "Expected Created, got %T", scheduleRes)

	// 3. User Lists Slots
	targetDate := time.Now().Add(48 * time.Hour) // into the future
	slotsRes, err := userClient.RoomsRoomIdSlotsListGet(ctx, api.RoomsRoomIdSlotsListGetParams{
		RoomId: room.ID,
		Date:   targetDate,
	})
	require.NoError(t, err)
	require.IsType(t, &api.RoomsRoomIdSlotsListGetOK{}, slotsRes)
	slotsList := slotsRes.(*api.RoomsRoomIdSlotsListGetOK)
	require.NotEmpty(t, slotsList.Slots)

	slotToBook := slotsList.Slots[0]

	// 4. User Creates Booking
	bookingReq := &api.BookingsCreatePostReq{
		SlotId: slotToBook.ID,
	}
	bookingRes, err := userClient.BookingsCreatePost(ctx, bookingReq)
	require.NoError(t, err)
	require.IsType(t, &api.BookingsCreatePostCreated{}, bookingRes)
	createdBookingRes := bookingRes.(*api.BookingsCreatePostCreated)
	booking := createdBookingRes.Booking.Value

	// 5. User Cancels Booking
	cancelRes, err := userClient.BookingsBookingIdCancelPost(
		ctx,
		api.BookingsBookingIdCancelPostParams{BookingId: booking.ID},
	)
	require.NoError(t, err)
	require.IsType(t, &api.BookingsBookingIdCancelPostOK{}, cancelRes)
	cancelledRes := cancelRes.(*api.BookingsBookingIdCancelPostOK)
	require.Equal(t, api.BookingStatusCancelled, cancelledRes.Booking.Value.Status)

	// 6. Idempotency test
	cancelRes2, err := userClient.BookingsBookingIdCancelPost(
		ctx,
		api.BookingsBookingIdCancelPostParams{BookingId: booking.ID},
	)
	require.NoError(t, err)
	require.IsType(t, &api.BookingsBookingIdCancelPostOK{}, cancelRes2)
	cancelledRes2 := cancelRes2.(*api.BookingsBookingIdCancelPostOK)
	require.Equal(t, api.BookingStatusCancelled, cancelledRes2.Booking.Value.Status)
}
