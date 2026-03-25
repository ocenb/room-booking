package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/avito-internships/test-backend-1-ocenb/internal/api"
	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger/logattr"
	authrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/auth"
)

func (h *Handler) DummyLoginPost(ctx context.Context, req *api.DummyLoginPostReq) (api.DummyLoginPostRes, error) {
	log := logger.FromContext(ctx).With(slog.String("role", string(req.Role)))
	ctx = logger.IntoContext(ctx, log)

	token, err := h.auth.DummyLogin(ctx, authrepo.Role(req.Role))
	if err != nil {
		return InternalError(ctx, fmt.Errorf("AuthHandler.DummyLogin: %w", err)), nil
	}
	return &api.Token{Token: token}, nil
}

func (h *Handler) LoginPost(ctx context.Context, req *api.LoginPostReq) (api.LoginPostRes, error) {
	log := logger.FromContext(ctx).With(slog.String("email", req.Email))
	ctx = logger.IntoContext(ctx, log)

	token, err := h.auth.Login(ctx, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, errs.ErrInvalidPassword) || errors.Is(err, errs.ErrUserNotFound) {
			logger.FromContext(ctx).Warn("AuthHandler.Login:", logattr.Err(err))
			return &api.LoginPostUnauthorized{
				Error: api.ErrorResponseError{
					Code:    api.ErrorResponseErrorCodeUNAUTHORIZED,
					Message: errs.ErrInvalidCredentials.Error(),
				},
			}, nil
		}
		return InternalError(ctx, fmt.Errorf("AuthHandler.Login: %w", err)), nil
	}
	return &api.Token{Token: token}, nil
}

func (h *Handler) RegisterPost(ctx context.Context, req *api.RegisterPostReq) (api.RegisterPostRes, error) {
	log := logger.FromContext(ctx).With(slog.String("email", req.Email), slog.String("role", string(req.Role)))
	ctx = logger.IntoContext(ctx, log)

	u, err := h.auth.Register(ctx, req.Email, req.Password, authrepo.Role(req.Role))
	if err != nil {
		if errors.Is(err, errs.ErrEmailAlreadyExists) {
			return &api.ErrorResponse{
				Error: InvalidRequestError(errs.ErrEmailAlreadyExists),
			}, nil
		}
		return InternalError(ctx, fmt.Errorf("AuthHandler.Register: %w", err)), nil
	}

	return &api.RegisterPostCreated{
		User: api.NewOptUser(api.User{
			ID:        u.ID,
			Email:     u.Email,
			Role:      api.UserRole(u.Role),
			CreatedAt: api.NewOptNilDateTime(u.CreatedAt),
		}),
	}, nil
}
