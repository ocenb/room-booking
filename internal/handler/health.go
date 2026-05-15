package handler

import (
	"context"
	"strings"

	"github.com/ocenb/room-booking/internal/api"
)

func (h *Handler) InfoGet(ctx context.Context) (api.InfoGetOK, error) {
	return api.InfoGetOK{Data: strings.NewReader("OK")}, nil
}
