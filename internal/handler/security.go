package handler

import (
	"context"
	"errors"
	"log/slog"

	"github.com/avito-internships/test-backend-1-ocenb/internal/api"
	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger/logattr"
	authrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/auth"
	"github.com/google/uuid"
)

type TokenValidator interface {
	ValidateToken(ctx context.Context, tokenString string) (uuid.UUID, authrepo.Role, error)
}

type Security struct {
	validator TokenValidator
	log       *slog.Logger
}

func NewSecurity(validator TokenValidator, log *slog.Logger) api.SecurityHandler {
	return &Security{validator: validator, log: log}
}

type ctxKey string

const (
	userIDKey ctxKey = "user_id"
	roleKey   ctxKey = "role"
)

func (s *Security) HandleBearerAuth(ctx context.Context,
	operationName api.OperationName, t api.BearerAuth) (context.Context, error) {
	token := t.GetToken()

	if token == "" {
		return ctx, errs.ErrUnauthorized
	}

	userID, role, err := s.validator.ValidateToken(ctx, token)
	if err != nil {
		if errors.Is(err, errs.ErrInvalidToken) {
			return ctx, errs.ErrUnauthorized
		}
		logger.FromContext(ctx).Error("internal server error", logattr.Err(err))
		return ctx, errors.New("internal server error")
	}

	ctx = context.WithValue(ctx, userIDKey, userID)
	ctx = context.WithValue(ctx, roleKey, role)

	enrichedLog := s.log.With(
		slog.String("user_id", userID.String()),
		slog.String("role", string(role)),
	)

	ctx = logger.IntoContext(ctx, enrichedLog)

	return ctx, nil
}

func getUserIDAndRole(ctx context.Context) (uuid.UUID, authrepo.Role, error) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)
	if !ok {
		return uuid.Nil, "", errors.New("getUserIDAndRole: failed to get userID from context")
	}
	role, ok := ctx.Value(roleKey).(authrepo.Role)
	if !ok {
		return uuid.Nil, "", errors.New("getUserIDAndRole: failed to get role from context")
	}
	return id, role, nil
}
