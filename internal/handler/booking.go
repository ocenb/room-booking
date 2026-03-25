package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"net/url"

	"github.com/avito-internships/test-backend-1-ocenb/internal/api"
	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger"
	authrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/auth"
	bookingrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/booking"
)

func mapBookingToAPI(b bookingrepo.Booking) (api.Booking, error) {
	apiB := api.Booking{
		ID:        b.ID,
		SlotId:    b.SlotID,
		UserId:    b.UserID,
		Status:    api.BookingStatus(string(b.Status)),
		CreatedAt: api.NewOptNilDateTime(b.CreatedAt),
	}
	if b.ConferenceLink != nil {
		uri, err := url.Parse(*b.ConferenceLink)
		if err != nil {
			return apiB, fmt.Errorf("mapBookingToAPI: failed to parse conference link: %w", err)
		}
		apiB.ConferenceLink = api.NewOptNilURI(*uri)
	}
	return apiB, nil
}

func (h *Handler) BookingsCreatePost(ctx context.Context,
	req *api.BookingsCreatePostReq) (api.BookingsCreatePostRes, error) {
	createConf := req.CreateConferenceLink.Or(false)

	log := logger.FromContext(ctx).With(slog.String("slot_id", req.SlotId.String()),
		slog.Bool("create_conf", createConf))
	ctx = logger.IntoContext(ctx, log)

	userID, role, err := getUserIDAndRole(ctx)
	if err != nil {
		return InternalError(ctx, fmt.Errorf("BookingHandler.Create: %w", err)), nil
	}
	if role != authrepo.RoleUser {
		return &api.BookingsCreatePostForbidden{
			Error: ForbiddenError(),
		}, nil
	}

	b, err := h.booking.Create(ctx, userID, req.SlotId, createConf)
	if err != nil {
		if errors.Is(err, errs.ErrSlotInPast) {
			return &api.BookingsCreatePostBadRequest{
				Error: InvalidRequestError(errs.ErrSlotInPast),
			}, nil
		}
		if errors.Is(err, errs.ErrSlotNotFound) {
			return &api.BookingsCreatePostNotFound{
				Error: api.ErrorResponseError{Code: api.ErrorResponseErrorCodeNOTFOUND, Message: errs.ErrSlotNotFound.Error()},
			}, nil
		}
		if errors.Is(err, errs.ErrSlotAlreadyBooked) {
			return &api.BookingsCreatePostConflict{
				Error: api.ErrorResponseError{Code: api.ErrorResponseErrorCodeSLOTALREADYBOOKED, Message: errs.ErrSlotAlreadyBooked.Error()},
			}, nil
		}
		return InternalError(ctx, fmt.Errorf("BookingHandler.Create: %w", err)), nil
	}

	apiBooking, err := mapBookingToAPI(*b)
	if err != nil {
		return InternalError(ctx, fmt.Errorf("BookingHandler.Create: %w", err)), nil
	}

	return &api.BookingsCreatePostCreated{
		Booking: api.NewOptBooking(apiBooking),
	}, nil
}

func (h *Handler) BookingsListGet(ctx context.Context,
	params api.BookingsListGetParams) (api.BookingsListGetRes, error) {
	page := params.Page.Or(1)
	pageSize := params.PageSize.Or(20)

	log := logger.FromContext(ctx).With(slog.Int("page", page), slog.Int("page_size", pageSize))
	ctx = logger.IntoContext(ctx, log)

	_, role, err := getUserIDAndRole(ctx)
	if err != nil {
		return InternalError(ctx, fmt.Errorf("BookingHandler.List: %w", err)), nil
	}
	if role != authrepo.RoleAdmin {
		return &api.BookingsListGetForbidden{
			Error: ForbiddenError(),
		}, nil
	}

	bookings, err := h.booking.ListAll(ctx, page, pageSize)
	if err != nil {
		return InternalError(ctx, fmt.Errorf("BookingHandler.List: %w", err)), nil
	}

	apiBookings := make([]api.Booking, 0, len(bookings))
	for _, b := range bookings {
		mapped, err := mapBookingToAPI(b)
		if err != nil {
			return InternalError(ctx, fmt.Errorf("BookingHandler.List: %w", err)), nil
		}
		apiBookings = append(apiBookings, mapped)
	}

	return &api.BookingsListGetOK{
		Bookings: apiBookings,
	}, nil
}

func (h *Handler) BookingsMyGet(ctx context.Context) (api.BookingsMyGetRes, error) {
	userID, role, err := getUserIDAndRole(ctx)
	if err != nil {
		return InternalError(ctx, fmt.Errorf("BookingHandler.My: %w", err)), nil
	}
	if role != authrepo.RoleUser {
		return &api.BookingsMyGetForbidden{
			Error: ForbiddenError(),
		}, nil
	}

	bookings, err := h.booking.ListMy(ctx, userID)
	if err != nil {
		return InternalError(ctx, fmt.Errorf("BookingHandler.My: %w", err)), nil
	}

	apiBookings := make([]api.Booking, 0, len(bookings))
	for _, b := range bookings {
		mapped, err := mapBookingToAPI(b)
		if err != nil {
			return InternalError(ctx, fmt.Errorf("BookingHandler.My: %w", err)), nil
		}
		apiBookings = append(apiBookings, mapped)
	}

	return &api.BookingsMyGetOK{
		Bookings: apiBookings,
	}, nil
}

func (h *Handler) BookingsBookingIdCancelPost(
	ctx context.Context,
	params api.BookingsBookingIdCancelPostParams,
) (api.BookingsBookingIdCancelPostRes, error) {
	userID, role, err := getUserIDAndRole(ctx)
	if err != nil {
		return InternalError(ctx, fmt.Errorf("BookingHandler.Cancel: %w", err)), nil
	}
	if role != authrepo.RoleUser {
		return &api.BookingsBookingIdCancelPostForbidden{
			Error: ForbiddenError(),
		}, nil
	}

	b, err := h.booking.Cancel(ctx, userID, params.BookingId)
	if err != nil {
		if errors.Is(err, errs.ErrBookingNotBelongToUser) {
			return &api.BookingsBookingIdCancelPostForbidden{
				Error: api.ErrorResponseError{Code: api.ErrorResponseErrorCodeFORBIDDEN, Message: errs.ErrBookingNotBelongToUser.Error()},
			}, nil
		}
		if errors.Is(err, errs.ErrBookingNotFound) {
			return &api.BookingsBookingIdCancelPostNotFound{
				Error: api.ErrorResponseError{Code: api.ErrorResponseErrorCodeBOOKINGNOTFOUND, Message: errs.ErrBookingNotFound.Error()},
			}, nil
		}
		if errors.Is(err, errs.ErrSlotInPast) {
			return &api.BookingsBookingIdCancelPostConflict{
				Error: api.ErrorResponseError{Code: api.ErrorResponseErrorCodeSLOTINPAST, Message: errs.ErrSlotInPast.Error()},
			}, nil
		}
		return InternalError(ctx, fmt.Errorf("BookingHandler.Cancel: %w", err)), nil
	}

	apiBooking, err := mapBookingToAPI(*b)
	if err != nil {
		return InternalError(ctx, fmt.Errorf("BookingHandler.Cancel: %w", err)), nil
	}

	return &api.BookingsBookingIdCancelPostOK{
		Booking: api.NewOptBooking(apiBooking),
	}, nil
}
