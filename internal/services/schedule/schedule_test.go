package schedule

import (
	"context"
	"errors"
	"testing"
	"time"

	schedulerepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/schedule"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type ScheduleServiceSuite struct {
	suite.Suite
	mockRepo        *MockRepo
	mockSlotService *MockSlotService
	tm              *transactor.Manager
	service         *Service
}

func (s *ScheduleServiceSuite) SetupTest() {
	s.mockRepo = NewMockRepo(s.T())
	s.mockSlotService = NewMockSlotService(s.T())
	s.tm = transactor.NewMock()
	s.service = New(s.mockRepo, s.mockSlotService, s.tm, 14)
}

func TestScheduleServiceSuite(t *testing.T) {
	suite.Run(t, new(ScheduleServiceSuite))
}

func (s *ScheduleServiceSuite) TestCreate_Success() {
	ctx := context.Background()
	roomID := uuid.Must(uuid.NewV7())
	daysOfWeek := []int{1, 2, 3}
	startTimeStr := "09:00"
	endTimeStr := "18:00"

	startTime, _ := time.Parse("15:04", startTimeStr)
	endTime, _ := time.Parse("15:04", endTimeStr)

	sched := &schedulerepo.Schedule{
		ID:         uuid.Must(uuid.NewV7()),
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}

	s.mockRepo.On("Create", mock.Anything, roomID, daysOfWeek, startTime, endTime).Return(sched, nil)
	s.mockSlotService.On("GenerateSlots", mock.Anything, sched, mock.AnythingOfType("time.Time"),
		mock.AnythingOfType("time.Time")).Return(nil)

	res, err := s.service.Create(ctx, roomID, daysOfWeek, startTimeStr, endTimeStr)

	s.Require().NoError(err)
	s.Equal(sched, res)
}

func (s *ScheduleServiceSuite) TestCreate_ParseStartTimeError() {
	ctx := context.Background()
	roomID := uuid.Must(uuid.NewV7())

	res, err := s.service.Create(ctx, roomID, []int{1}, "invalid", "18:00")

	s.Require().Error(err)
	s.Nil(res)
}

func (s *ScheduleServiceSuite) TestCreate_ParseEndTimeError() {
	ctx := context.Background()
	roomID := uuid.Must(uuid.NewV7())

	res, err := s.service.Create(ctx, roomID, []int{1}, "09:00", "invalid")

	s.Require().Error(err)
	s.Nil(res)
}

func (s *ScheduleServiceSuite) TestCreate_RepoError() {
	ctx := context.Background()
	roomID := uuid.Must(uuid.NewV7())
	daysOfWeek := []int{1, 2, 3}
	startTimeStr := "09:00"
	endTimeStr := "18:00"

	startTime, _ := time.Parse("15:04", startTimeStr)
	endTime, _ := time.Parse("15:04", endTimeStr)

	s.mockRepo.On("Create", mock.Anything, roomID, daysOfWeek, startTime, endTime).Return(nil, errors.New("db error"))

	res, err := s.service.Create(ctx, roomID, daysOfWeek, startTimeStr, endTimeStr)

	s.Require().Error(err)
	s.Nil(res)
}

func (s *ScheduleServiceSuite) TestCreate_SlotGenerateError() {
	ctx := context.Background()
	roomID := uuid.Must(uuid.NewV7())
	daysOfWeek := []int{1, 2, 3}
	startTimeStr := "09:00"
	endTimeStr := "18:00"

	startTime, _ := time.Parse("15:04", startTimeStr)
	endTime, _ := time.Parse("15:04", endTimeStr)

	sched := &schedulerepo.Schedule{
		ID:         uuid.Must(uuid.NewV7()),
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}

	s.mockRepo.On("Create", mock.Anything, roomID, daysOfWeek, startTime, endTime).Return(sched, nil)
	s.mockSlotService.On("GenerateSlots", mock.Anything, sched, mock.AnythingOfType("time.Time"),
		mock.AnythingOfType("time.Time")).Return(errors.New("slot error"))

	res, err := s.service.Create(ctx, roomID, daysOfWeek, startTimeStr, endTimeStr)

	s.Require().Error(err)
	s.Nil(res)
}
