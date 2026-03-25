package handler

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/avito-internships/test-backend-1-ocenb/internal/api"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger"
	authrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/auth"
	roomrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/room"
)

func mapRoomToAPI(rm roomrepo.Room) api.Room {
	apiRoom := api.Room{
		ID:        rm.ID,
		Name:      rm.Name,
		CreatedAt: api.NewOptNilDateTime(rm.CreatedAt),
	}
	if rm.Description == nil {
		apiRoom.Description = api.OptNilString{Null: true, Set: true}
	} else {
		apiRoom.Description = api.NewOptNilString(*rm.Description)
	}
	if rm.Capacity == nil {
		apiRoom.Capacity = api.OptNilInt{Null: true, Set: true}
	} else {
		apiRoom.Capacity = api.NewOptNilInt(*rm.Capacity)
	}
	return apiRoom
}

func (h *Handler) RoomsCreatePost(ctx context.Context, req *api.RoomsCreatePostReq) (api.RoomsCreatePostRes, error) {
	var capacity *int
	if req.Capacity.Set && !req.Capacity.Null {
		capacity = &req.Capacity.Value
	}
	var desc *string
	if req.Description.Set && !req.Description.Null {
		desc = &req.Description.Value
	}

	log := logger.FromContext(ctx).With(slog.String("room_name", req.Name), slog.Any("room_capacity", capacity))
	ctx = logger.IntoContext(ctx, log)

	_, role, err := getUserIDAndRole(ctx)
	if err != nil {
		return InternalError(ctx, fmt.Errorf("RoomHandler.Create: %w", err)), nil
	}
	if role != authrepo.RoleAdmin {
		return &api.RoomsCreatePostForbidden{
			Error: ForbiddenError(),
		}, nil
	}

	rm, err := h.room.Create(ctx, req.Name, desc, capacity)
	if err != nil {
		return InternalError(ctx, fmt.Errorf("RoomHandler.Create: %w", err)), nil
	}

	apiRoom := mapRoomToAPI(*rm)

	return &api.RoomsCreatePostCreated{
		Room: api.NewOptRoom(apiRoom),
	}, nil
}

func (h *Handler) RoomsListGet(ctx context.Context) (api.RoomsListGetRes, error) {
	rooms, err := h.room.List(ctx)
	if err != nil {
		return InternalError(ctx, fmt.Errorf("RoomHandler.List: %w", err)), nil
	}

	apiRooms := make([]api.Room, 0, len(rooms))
	for _, rm := range rooms {
		apiRooms = append(apiRooms, mapRoomToAPI(rm))
	}

	return &api.RoomsListGetOK{
		Rooms: apiRooms,
	}, nil
}
