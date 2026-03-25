package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/avito-internships/test-backend-1-ocenb/internal/api"
	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger"
	authrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/auth"
)

func (h *Handler) RoomsRoomIdScheduleCreatePost(ctx context.Context, req *api.Schedule,
	params api.RoomsRoomIdScheduleCreatePostParams) (api.RoomsRoomIdScheduleCreatePostRes, error) {
	if params.RoomId != req.RoomId {
		return &api.RoomsRoomIdScheduleCreatePostBadRequest{
			Error: api.ErrorResponseError{
				Code:    api.ErrorResponseErrorCodeINVALIDREQUEST,
				Message: "roomId in path and body must match",
			},
		}, nil
	}

	log := logger.FromContext(ctx).With(slog.String("room_id", params.RoomId.String()),
		slog.Any("days_of_week", req.DaysOfWeek), slog.String("start_time", req.StartTime),
		slog.String("end_time", req.EndTime))
	ctx = logger.IntoContext(ctx, log)

	_, role, err := getUserIDAndRole(ctx)
	if err != nil {
		return InternalError(ctx, fmt.Errorf("ScheduleHandler.Create: %w", err)), nil
	}
	if role != authrepo.RoleAdmin {
		return &api.RoomsRoomIdScheduleCreatePostForbidden{
			Error: ForbiddenError(),
		}, nil
	}

	startMins, err := timeToMinutes(req.StartTime)
	if err != nil {
		return &api.RoomsRoomIdScheduleCreatePostBadRequest{
			Error: api.ErrorResponseError{
				Code:    api.ErrorResponseErrorCodeINVALIDREQUEST,
				Message: "invalid startTime",
			},
		}, nil
	}

	endMins, err := timeToMinutes(req.EndTime)
	if err != nil {
		return &api.RoomsRoomIdScheduleCreatePostBadRequest{
			Error: api.ErrorResponseError{
				Code:    api.ErrorResponseErrorCodeINVALIDREQUEST,
				Message: "invalid endTime",
			},
		}, nil
	}

	if startMins >= endMins {
		return &api.RoomsRoomIdScheduleCreatePostBadRequest{
			Error: api.ErrorResponseError{
				Code:    api.ErrorResponseErrorCodeINVALIDREQUEST,
				Message: "startTime must be before endTime",
			},
		}, nil
	}

	if (endMins-startMins)%30 != 0 {
		return &api.RoomsRoomIdScheduleCreatePostBadRequest{
			Error: api.ErrorResponseError{
				Code:    api.ErrorResponseErrorCodeINVALIDREQUEST,
				Message: "schedule duration must be a multiple of 30 minutes",
			},
		}, nil
	}

	sched, err := h.schedule.Create(ctx, params.RoomId, req.DaysOfWeek, req.StartTime, req.EndTime)
	if err != nil {
		if errors.Is(err, errs.ErrScheduleExists) {
			return &api.RoomsRoomIdScheduleCreatePostConflict{
				Error: api.ErrorResponseError{
					Code:    api.ErrorResponseErrorCodeSCHEDULEEXISTS,
					Message: errs.ErrScheduleExists.Error(),
				},
			}, nil
		}
		if errors.Is(err, errs.ErrRoomNotFound) {
			return &api.RoomsRoomIdScheduleCreatePostNotFound{
				Error: api.ErrorResponseError{
					Code:    api.ErrorResponseErrorCodeROOMNOTFOUND,
					Message: errs.ErrRoomNotFound.Error(),
				},
			}, nil
		}

		return InternalError(ctx, fmt.Errorf("ScheduleHandler.Create: %w", err)), nil
	}

	return &api.RoomsRoomIdScheduleCreatePostCreated{
		Schedule: api.NewOptSchedule(api.Schedule{
			RoomId:     sched.RoomID,
			StartTime:  req.StartTime,
			EndTime:    req.EndTime,
			DaysOfWeek: sched.DaysOfWeek,
		}),
	}, nil
}

// timeToMinutes converts a string in the format “HH:MM” or “H:MM” into the number of minutes from 00:00.
func timeToMinutes(t string) (int, error) {
	parts := strings.Split(t, ":")
	if len(parts) != 2 {
		return 0, errors.New("invalid time format")
	}

	hours, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("invalid hours: %w", err)
	}

	minutes, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, fmt.Errorf("invalid minutes: %w", err)
	}

	return hours*60 + minutes, nil
}
