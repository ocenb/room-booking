package slot

import (
	"context"
	"errors"
	"testing"
	"time"

	schedulerepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/schedule"
	slotrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/slot"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type SlotServiceSuite struct {
	suite.Suite
	mockRepo *MockRepo
	service  *Service
}

func (s *SlotServiceSuite) SetupTest() {
	s.mockRepo = NewMockRepo(s.T())
	s.service = New(s.mockRepo)
}

func TestSlotServiceSuite(t *testing.T) {
	suite.Run(t, new(SlotServiceSuite))
}

func (s *SlotServiceSuite) TestListAvailable_Success() {
	ctx := context.Background()
	roomID := uuid.Must(uuid.NewV7())
	date := time.Now()
	expected := []slotrepo.Slot{{ID: uuid.Must(uuid.NewV7())}}

	s.mockRepo.On("ListAvailable", mock.Anything, roomID, date).Return(expected, nil)

	res, err := s.service.ListAvailable(ctx, roomID, date)

	s.Require().NoError(err)
	s.Equal(expected, res)
}

func (s *SlotServiceSuite) TestListAvailable_Error() {
	ctx := context.Background()
	roomID := uuid.Must(uuid.NewV7())
	date := time.Now()

	s.mockRepo.On("ListAvailable", mock.Anything, roomID, date).Return(nil, errors.New("db error"))

	res, err := s.service.ListAvailable(ctx, roomID, date)

	s.Require().Error(err)
	s.Nil(res)
}

func (s *SlotServiceSuite) TestGenerateSlots_Success() {
	ctx := context.Background()
	sched := &schedulerepo.Schedule{
		RoomID:     uuid.Must(uuid.NewV7()),
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  time.Date(0, 1, 1, 9, 0, 0, 0, time.UTC),
		EndTime:    time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC),
	}
	fromDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	toDate := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)

	s.mockRepo.On("BulkCreate", mock.Anything, mock.MatchedBy(func(slots []slotrepo.Slot) bool {
		return len(slots) > 0
	})).Return(nil)

	err := s.service.GenerateSlots(ctx, sched, fromDate, toDate)

	s.NoError(err)
}

func (s *SlotServiceSuite) TestGenerateSlots_Empty() {
	ctx := context.Background()
	sched := &schedulerepo.Schedule{
		RoomID:     uuid.Must(uuid.NewV7()),
		DaysOfWeek: []int{}, // No valid days
		StartTime:  time.Date(0, 1, 1, 9, 0, 0, 0, time.UTC),
		EndTime:    time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC),
	}
	fromDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	toDate := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)

	err := s.service.GenerateSlots(ctx, sched, fromDate, toDate)

	s.NoError(err)
}

func (s *SlotServiceSuite) TestGenerateSlots_RepoError() {
	ctx := context.Background()
	sched := &schedulerepo.Schedule{
		RoomID:     uuid.Must(uuid.NewV7()),
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  time.Date(0, 1, 1, 9, 0, 0, 0, time.UTC),
		EndTime:    time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC),
	}
	fromDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	toDate := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)

	s.mockRepo.On("BulkCreate", mock.Anything, mock.MatchedBy(func(slots []slotrepo.Slot) bool {
		return len(slots) > 0
	})).Return(errors.New("db error"))

	err := s.service.GenerateSlots(ctx, sched, fromDate, toDate)

	s.Error(err)
}
