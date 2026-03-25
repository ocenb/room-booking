package room

import (
	"context"
	"errors"
	"testing"

	roomrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/room"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type RoomServiceSuite struct {
	suite.Suite
	mockRepo *MockRepo
	tm       *transactor.Manager
	service  *Service
}

func (s *RoomServiceSuite) SetupTest() {
	s.mockRepo = NewMockRepo(s.T())
	s.tm = transactor.NewMock()
	s.service = New(s.mockRepo, s.tm)
}

func TestRoomServiceSuite(t *testing.T) {
	suite.Run(t, new(RoomServiceSuite))
}

func (s *RoomServiceSuite) TestCreate_Success() {
	ctx := context.Background()
	name := "Room A"
	desc := "Description"
	capacity := 10
	expected := &roomrepo.Room{Name: name}

	s.mockRepo.On("Create", mock.Anything, name, &desc, &capacity).Return(expected, nil)

	res, err := s.service.Create(ctx, name, &desc, &capacity)

	s.Require().NoError(err)
	s.Equal(expected, res)
}

func (s *RoomServiceSuite) TestCreate_Error() {
	ctx := context.Background()
	name := "Room A"

	s.mockRepo.On("Create", mock.Anything, name, (*string)(nil), (*int)(nil)).Return(nil, errors.New("db error"))

	res, err := s.service.Create(ctx, name, nil, nil)

	s.Require().Error(err)
	s.Nil(res)
}

func (s *RoomServiceSuite) TestList_Success() {
	ctx := context.Background()
	expected := []roomrepo.Room{{Name: "Room A"}}

	s.mockRepo.On("List", mock.Anything).Return(expected, nil)

	res, err := s.service.List(ctx)

	s.Require().NoError(err)
	s.Equal(expected, res)
}

func (s *RoomServiceSuite) TestList_Error() {
	ctx := context.Background()

	s.mockRepo.On("List", mock.Anything).Return(nil, errors.New("db error"))

	res, err := s.service.List(ctx)

	s.Require().Error(err)
	s.Nil(res)
}
