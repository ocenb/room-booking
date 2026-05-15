package worker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	schedulerepo "github.com/ocenb/room-booking/internal/repos/schedule"
)

type SlotGeneratorSuite struct {
	suite.Suite
	mockScheduleRepo *MockScheduleRepo
	mockSlotService  *MockSlotService
	generator        *SlotGenerator
}

func (s *SlotGeneratorSuite) SetupTest() {
	s.mockScheduleRepo = NewMockScheduleRepo(s.T())
	s.mockSlotService = NewMockSlotService(s.T())
	s.generator = NewSlotGenerator(s.mockScheduleRepo, s.mockSlotService, 14, time.Hour,
		slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestSlotGeneratorSuite(t *testing.T) {
	suite.Run(t, new(SlotGeneratorSuite))
}

func (s *SlotGeneratorSuite) TestNewSlotGenerator() {
	s.NotNil(s.generator)
	s.Equal(14, s.generator.genDaysAhead)
	s.Equal(time.Hour, s.generator.interval)
}

func (s *SlotGeneratorSuite) TestGenerate_Success() {
	ctx := context.Background()
	schedules := []schedulerepo.Schedule{
		{ID: uuid.Must(uuid.NewV7()), RoomID: uuid.Must(uuid.NewV7()), DaysOfWeek: []int{1, 2, 3}},
	}

	s.mockScheduleRepo.On("ListPaginated", mock.Anything, mock.Anything, mock.Anything).Return(schedules, nil).Once()
	s.mockScheduleRepo.On("ListPaginated", mock.Anything, mock.Anything, mock.Anything).Return([]schedulerepo.Schedule{}, nil)
	s.mockSlotService.On("GenerateSlots", mock.Anything, &schedules[0],
		mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).Return(nil)

	s.generator.generate(ctx)
}

func (s *SlotGeneratorSuite) TestGenerate_ListPaginatedError() {
	ctx := context.Background()

	s.mockScheduleRepo.On("ListPaginated", mock.Anything, mock.Anything, mock.Anything).Return(nil, errors.New("db error"))

	s.generator.generate(ctx)
}

func (s *SlotGeneratorSuite) TestGenerate_Empty() {
	ctx := context.Background()

	s.mockScheduleRepo.On("ListPaginated", mock.Anything, mock.Anything, mock.Anything).Return([]schedulerepo.Schedule{}, nil)

	s.generator.generate(ctx)
}

func (s *SlotGeneratorSuite) TestGenerate_PartialFailure() {
	ctx := context.Background()
	schedules := []schedulerepo.Schedule{
		{ID: uuid.Must(uuid.NewV7()), RoomID: uuid.Must(uuid.NewV7()), DaysOfWeek: []int{1}},
		{ID: uuid.Must(uuid.NewV7()), RoomID: uuid.Must(uuid.NewV7()), DaysOfWeek: []int{2}},
	}

	s.mockScheduleRepo.On("ListPaginated", mock.Anything, mock.Anything, mock.Anything).Return(schedules, nil).Once()
	s.mockScheduleRepo.On("ListPaginated", mock.Anything, mock.Anything, mock.Anything).Return([]schedulerepo.Schedule{}, nil)
	s.mockSlotService.On("GenerateSlots", mock.Anything, &schedules[0],
		mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).Return(errors.New("fail"))
	s.mockSlotService.On("GenerateSlots", mock.Anything, &schedules[1],
		mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).Return(nil)

	s.generator.generate(ctx)
}

func (s *SlotGeneratorSuite) TestRun_StopsOnCancel() {
	ctx, cancel := context.WithCancel(context.Background())

	s.mockScheduleRepo.On("ListPaginated", mock.Anything, mock.Anything, mock.Anything).Return([]schedulerepo.Schedule{}, nil)

	done := make(chan struct{})
	go func() {
		s.generator.Run(ctx)
		close(done)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case <-done:
		// OK
	case <-time.After(2 * time.Second):
		s.Fail("Run did not stop on context cancellation")
	}
}
