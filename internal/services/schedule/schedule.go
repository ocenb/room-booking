package schedule

import (
	"context"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	schedulerepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/schedule"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
	"github.com/google/uuid"
)

type Repo interface {
	Create(ctx context.Context, roomID uuid.UUID, daysOfWeek []int,
		startTime, endTime time.Time) (*schedulerepo.Schedule, error)
}

type SlotService interface {
	GenerateSlots(ctx context.Context, sched *schedulerepo.Schedule, fromDate, toDate time.Time) error
}

type Service struct {
	scheduleRepo Repo
	slotService  SlotService
	tm           *transactor.Manager
	genDaysAhead int
}

func New(scheduleRepo Repo, slotService SlotService, tm *transactor.Manager, genDaysAhead int) *Service {
	return &Service{
		scheduleRepo: scheduleRepo,
		slotService:  slotService,
		tm:           tm,
		genDaysAhead: genDaysAhead,
	}
}

func (s *Service) Create(ctx context.Context, roomID uuid.UUID, daysOfWeek []int,
	startTimeStr, endTimeStr string) (*schedulerepo.Schedule, error) {
	startTime, err := time.Parse("15:04", startTimeStr)
	if err != nil {
		return nil, fmt.Errorf("ScheduleService.Create: %w: %w", errs.ErrScheduleParseStartTime, err)
	}

	endTime, err := time.Parse("15:04", endTimeStr)
	if err != nil {
		return nil, fmt.Errorf("ScheduleService.Create: %w: %w", errs.ErrScheduleParseEndTime, err)
	}

	var sched *schedulerepo.Schedule
	err = s.tm.Run(ctx, func(ctxTx context.Context) error {
		sched, err = s.scheduleRepo.Create(ctxTx, roomID, daysOfWeek, startTime, endTime)
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		startDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		endDate := startDate.Add(time.Duration(s.genDaysAhead) * 24 * time.Hour)

		return s.slotService.GenerateSlots(ctxTx, sched, startDate, endDate)
	})
	if err != nil {
		return nil, fmt.Errorf("ScheduleService.Create: %w", err)
	}

	return sched, nil
}
