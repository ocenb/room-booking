package handler

import (
	"context"
	"errors"
	"fmt"

	"github.com/ocenb/room-booking/internal/api"
	"github.com/ocenb/room-booking/internal/domain/errs"
)

func (h *Handler) RoomsRoomIdSlotsListGet(ctx context.Context,
	params api.RoomsRoomIdSlotsListGetParams) (api.RoomsRoomIdSlotsListGetRes, error) {
	slots, err := h.slot.ListAvailable(ctx, params.RoomId, params.Date)
	if err != nil {
		if errors.Is(err, errs.ErrRoomNotFound) {
			return &api.RoomsRoomIdSlotsListGetNotFound{
				Error: api.ErrorResponseError{
					Code:    api.ErrorResponseErrorCodeROOMNOTFOUND,
					Message: errs.ErrRoomNotFound.Error(),
				},
			}, nil
		}
		return InternalError(ctx, fmt.Errorf("RoomsRoomIdSlotsListGet: %w", err)), nil
	}

	apiSlots := make([]api.Slot, 0, len(slots))
	for _, sl := range slots {
		apiSlots = append(apiSlots, api.Slot{
			ID:     sl.ID,
			RoomId: sl.RoomID,
			Start:  sl.StartAt,
			End:    sl.EndAt,
		})
	}

	return &api.RoomsRoomIdSlotsListGetOK{
		Slots: apiSlots,
	}, nil
}
