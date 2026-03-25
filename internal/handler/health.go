package handler

import (
	"context"
	"strings"

	"github.com/avito-internships/test-backend-1-ocenb/internal/api"
)

func (h *Handler) InfoGet(ctx context.Context) (api.InfoGetOK, error) {
	return api.InfoGetOK{Data: strings.NewReader("OK")}, nil
}
