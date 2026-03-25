package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	authrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/auth"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
)

type Repo interface {
	CreateUser(ctx context.Context, email, passwordHash string, role authrepo.Role) (*authrepo.User, error)
	GetByEmail(ctx context.Context, email string) (*authrepo.User, error)
	CreateSession(ctx context.Context, sessionID uuid.UUID, userID uuid.UUID, expiresAt time.Time) error
	CheckSessionExists(ctx context.Context, sessionID uuid.UUID) (bool, error)
}

type Service struct {
	repo           Repo
	tm             *transactor.Manager
	jwtSecret      string
	jwtExpiration  time.Duration
	bcryptCost     int
	dummyUserUUID  uuid.UUID
	dummyAdminUUID uuid.UUID
}

func New(repo Repo, tm *transactor.Manager, jwtSecret string, jwtExpiration time.Duration, bcryptCost int,
	dummyUserUUID, dummyAdminUUID uuid.UUID) *Service {
	return &Service{
		repo:           repo,
		tm:             tm,
		jwtSecret:      jwtSecret,
		jwtExpiration:  jwtExpiration,
		bcryptCost:     bcryptCost,
		dummyUserUUID:  dummyUserUUID,
		dummyAdminUUID: dummyAdminUUID,
	}
}

func (s *Service) Register(ctx context.Context, email, password string, role authrepo.Role) (*authrepo.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("AuthService.Register: failed to hash password: %w", err)
	}

	var user *authrepo.User
	err = s.tm.Run(ctx, func(ctxTx context.Context) error {
		var err error
		user, err = s.repo.CreateUser(ctxTx, email, string(hash), role)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("AuthService.Register: %w", err)
	}
	return user, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	var user *authrepo.User
	var token string

	err := s.tm.Run(ctx, func(ctxTx context.Context) error {
		var err error
		user, err = s.repo.GetByEmail(ctxTx, email)
		if err != nil {
			return err
		}

		if err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
			return errs.ErrInvalidPassword
		}

		token, err = s.generateToken(ctxTx, user.ID, user.Role)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("AuthService.Login: %w", err)
	}
	return token, nil
}

func (s *Service) DummyLogin(ctx context.Context, role authrepo.Role) (string, error) {
	dummyID := s.dummyUserUUID
	if role == authrepo.RoleAdmin {
		dummyID = s.dummyAdminUUID
	}
	token, err := s.generateToken(ctx, dummyID, role)
	if err != nil {
		return "", fmt.Errorf("AuthService.DummyLogin: %w", err)
	}
	return token, nil
}

func (s *Service) generateToken(ctx context.Context, userID uuid.UUID, role authrepo.Role) (string, error) {
	expiresAt := time.Now().Add(s.jwtExpiration)

	jti, err := uuid.NewV7()
	if err != nil {
		return "", fmt.Errorf("AuthService.generateToken: failed to generate jti: %w", err)
	}

	claims := jwt.MapClaims{
		"jti":     jti.String(),
		"user_id": userID.String(),
		"role":    role,
		"exp":     expiresAt.Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("generateToken: failed to sign token: %w", err)
	}

	err = s.repo.CreateSession(ctx, jti, userID, expiresAt)
	if err != nil {
		return "", fmt.Errorf("generateToken: failed to create session in db: %w", err)
	}

	return tokenString, nil
}

func (s *Service) ValidateToken(ctx context.Context, tokenString string) (uuid.UUID, authrepo.Role, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("ValidateToken: unexpected signing method: %v", t.Method.Alg())
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return uuid.Nil, "", fmt.Errorf("ValidateToken: %w: %w", errs.ErrInvalidToken, err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, "", fmt.Errorf("ValidateToken: %w: %w", errs.ErrInvalidToken, err)
	}

	jtiStr, ok := claims["jti"].(string)
	if !ok {
		return uuid.Nil, "", fmt.Errorf("ValidateToken: jti not found or not a string: %w", errs.ErrInvalidToken)
	}
	jti, err := uuid.Parse(jtiStr)
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("ValidateToken: %w: %w", errs.ErrInvalidToken, err)
	}

	userIDStr, ok := claims["user_id"].(string)
	if !ok {
		return uuid.Nil, "", fmt.Errorf("ValidateToken: user_id not found or not a string: %w: %w",
			errs.ErrInvalidToken, err)
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("ValidateToken: %w: %w", errs.ErrInvalidToken, err)
	}

	roleStr, ok := claims["role"].(string)
	if !ok {
		return uuid.Nil, "", fmt.Errorf("ValidateToken: role not found or not a string: %w", errs.ErrInvalidToken)
	}

	role := authrepo.Role(roleStr)

	exists, err := s.repo.CheckSessionExists(ctx, jti)
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("ValidateToken: %w", err)
	}
	if !exists {
		return uuid.Nil, "", fmt.Errorf("ValidateToken: session not found or expired: %w", errs.ErrInvalidToken)
	}

	return userID, role, nil
}
