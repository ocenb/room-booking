package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	authrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/auth"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"golang.org/x/crypto/bcrypt"
)

type AuthServiceSuite struct {
	suite.Suite
	mockRepo       *MockRepo
	tm             *transactor.Manager
	service        *Service
	dummyUserUUID  uuid.UUID
	dummyAdminUUID uuid.UUID
}

func (s *AuthServiceSuite) SetupTest() {
	s.mockRepo = NewMockRepo(s.T())
	s.tm = transactor.NewMock()
	s.dummyUserUUID = uuid.Must(uuid.NewV7())
	s.dummyAdminUUID = uuid.Must(uuid.NewV7())
	s.service = New(s.mockRepo, s.tm, "secret", time.Hour, 4, s.dummyUserUUID, s.dummyAdminUUID)
}

func TestAuthServiceSuite(t *testing.T) {
	suite.Run(t, new(AuthServiceSuite))
}

func (s *AuthServiceSuite) TestRegister_Success() {
	ctx := context.Background()
	email := "test@test.com"
	password := "password"
	role := authrepo.RoleUser

	expectedUser := &authrepo.User{
		ID:    uuid.Must(uuid.NewV7()),
		Email: email,
		Role:  role,
	}

	s.mockRepo.On("CreateUser", mock.Anything, email, mock.AnythingOfType("string"), role).Return(expectedUser, nil)

	res, err := s.service.Register(ctx, email, password, role)

	s.Require().NoError(err)
	s.Equal(expectedUser, res)
}

func (s *AuthServiceSuite) TestRegister_RepoError() {
	ctx := context.Background()
	email := "test@test.com"
	password := "password"
	role := authrepo.RoleUser

	s.mockRepo.On("CreateUser", mock.Anything, email, mock.AnythingOfType("string"), role).Return(nil, errors.New("db error"))

	res, err := s.service.Register(ctx, email, password, role)

	s.Require().Error(err)
	s.Nil(res)
}

func (s *AuthServiceSuite) TestLogin_Success() {
	ctx := context.Background()
	email := "test@test.com"
	password := "password"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 4)

	user := &authrepo.User{
		ID:           uuid.Must(uuid.NewV7()),
		Email:        email,
		PasswordHash: string(hash),
		Role:         authrepo.RoleUser,
	}

	s.mockRepo.On("GetByEmail", mock.Anything, email).Return(user, nil)
	s.mockRepo.On("CreateSession", mock.Anything, mock.AnythingOfType("uuid.UUID"),
		user.ID, mock.AnythingOfType("time.Time")).Return(nil)

	token, err := s.service.Login(ctx, email, password)

	s.Require().NoError(err)
	s.NotEmpty(token)
}

func (s *AuthServiceSuite) TestLogin_UserNotFound() {
	ctx := context.Background()
	email := "test@test.com"
	password := "password"

	s.mockRepo.On("GetByEmail", mock.Anything, email).Return(nil, errors.New("not found"))

	token, err := s.service.Login(ctx, email, password)

	s.Require().Error(err)
	s.Empty(token)
}

func (s *AuthServiceSuite) TestLogin_InvalidPassword() {
	ctx := context.Background()
	email := "test@test.com"
	password := "password"
	hash, _ := bcrypt.GenerateFromPassword([]byte("wrongpassword"), 4)

	user := &authrepo.User{
		ID:           uuid.Must(uuid.NewV7()),
		Email:        email,
		PasswordHash: string(hash),
		Role:         authrepo.RoleUser,
	}

	s.mockRepo.On("GetByEmail", mock.Anything, email).Return(user, nil)

	token, err := s.service.Login(ctx, email, password)

	s.Require().ErrorIs(err, errs.ErrInvalidPassword)
	s.Empty(token)
}

func (s *AuthServiceSuite) TestDummyLogin_Success() {
	ctx := context.Background()

	s.mockRepo.On("CreateSession", mock.Anything, mock.AnythingOfType("uuid.UUID"),
		s.dummyUserUUID, mock.AnythingOfType("time.Time")).Return(nil)

	token, err := s.service.DummyLogin(ctx, authrepo.RoleUser)

	s.Require().NoError(err)
	s.NotEmpty(token)
}

func (s *AuthServiceSuite) TestDummyLogin_AdminSuccess() {
	ctx := context.Background()

	s.mockRepo.On("CreateSession", mock.Anything, mock.AnythingOfType("uuid.UUID"),
		s.dummyAdminUUID, mock.AnythingOfType("time.Time")).Return(nil)

	token, err := s.service.DummyLogin(ctx, authrepo.RoleAdmin)

	s.Require().NoError(err)
	s.NotEmpty(token)
}

func (s *AuthServiceSuite) TestDummyLogin_SessionError() {
	ctx := context.Background()

	s.mockRepo.On("CreateSession", mock.Anything, mock.AnythingOfType("uuid.UUID"),
		s.dummyUserUUID, mock.AnythingOfType("time.Time")).Return(errors.New("db error"))

	token, err := s.service.DummyLogin(ctx, authrepo.RoleUser)

	s.Require().Error(err)
	s.Empty(token)
}

func (s *AuthServiceSuite) TestValidateToken_Success() {
	ctx := context.Background()

	s.mockRepo.On("CreateSession", mock.Anything, mock.AnythingOfType("uuid.UUID"),
		s.dummyUserUUID, mock.AnythingOfType("time.Time")).Return(nil)

	token, _ := s.service.DummyLogin(ctx, authrepo.RoleUser)

	s.mockRepo.On("CheckSessionExists", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(true, nil)

	userID, role, err := s.service.ValidateToken(ctx, token)

	s.Require().NoError(err)
	s.Equal(s.dummyUserUUID, userID)
	s.Equal(authrepo.RoleUser, role)
}

func (s *AuthServiceSuite) TestValidateToken_InvalidSignature() {
	ctx := context.Background()

	invalidToken := "invalid.token.string"

	userID, role, err := s.service.ValidateToken(ctx, invalidToken)

	s.Require().Error(err)
	s.Equal(uuid.Nil, userID)
	s.Empty(role)
}

func (s *AuthServiceSuite) TestValidateToken_SessionNotExists() {
	ctx := context.Background()

	s.mockRepo.On("CreateSession", mock.Anything, mock.AnythingOfType("uuid.UUID"),
		s.dummyUserUUID, mock.AnythingOfType("time.Time")).Return(nil)

	token, _ := s.service.DummyLogin(ctx, authrepo.RoleUser)

	s.mockRepo.On("CheckSessionExists", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(false, nil)

	userID, role, err := s.service.ValidateToken(ctx, token)

	s.Require().ErrorIs(err, errs.ErrInvalidToken)
	s.Equal(uuid.Nil, userID)
	s.Empty(role)
}

func (s *AuthServiceSuite) TestValidateToken_DbError() {
	ctx := context.Background()

	s.mockRepo.On("CreateSession", mock.Anything, mock.AnythingOfType("uuid.UUID"),
		s.dummyUserUUID, mock.AnythingOfType("time.Time")).Return(nil)

	token, _ := s.service.DummyLogin(ctx, authrepo.RoleUser)

	s.mockRepo.On("CheckSessionExists", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(false, errors.New("db error"))

	userID, role, err := s.service.ValidateToken(ctx, token)

	s.Require().Error(err)
	s.Equal(uuid.Nil, userID)
	s.Empty(role)
}
