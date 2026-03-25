package slot

import (
	"context"
	"fmt"
	"slices"
	"time"

	schedulerepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/schedule"
	slotrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/slot"
	"github.com/google/uuid"
)

type Repo interface {
	BulkCreate(ctx context.Context, slots []slotrepo.Slot) error
	ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]slotrepo.Slot, error)
}

type Service struct {
	repo Repo
}

func New(repo Repo) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]slotrepo.Slot, error) {
	slots, err := s.repo.ListAvailable(ctx, roomID, date)
	if err != nil {
		return nil, fmt.Errorf("SlotService.ListAvailable: %w", err)
	}
	return slots, nil
}

func (s *Service) GenerateSlots(ctx context.Context, sched *schedulerepo.Schedule, fromDate, toDate time.Time) error {
	var slotsToCreate []slotrepo.Slot

	currentDate := fromDate
	for !currentDate.After(toDate) {
		dayOfWeekNum := int(currentDate.Weekday())
		if dayOfWeekNum == 0 {
			dayOfWeekNum = 7
		}

		isValidDay := slices.Contains(sched.DaysOfWeek, dayOfWeekNum)

		if isValidDay {
			startDt := time.Date(currentDate.Year(), currentDate.Month(), currentDate.Day(),
				sched.StartTime.Hour(), sched.StartTime.Minute(), 0, 0, time.UTC)

			endDt := time.Date(currentDate.Year(), currentDate.Month(), currentDate.Day(),
				sched.EndTime.Hour(), sched.EndTime.Minute(), 0, 0, time.UTC)

			currSlotStart := startDt
			for currSlotStart.Before(endDt) {
				currSlotEnd := currSlotStart.Add(30 * time.Minute)

				if currSlotEnd.After(endDt) {
					break
				}

				id, err := uuid.NewV7()
				if err != nil {
					return fmt.Errorf("SlotService.GenerateSlots: failed to generate id: %w", err)
				}

				slotsToCreate = append(slotsToCreate, slotrepo.Slot{
					ID:      id,
					RoomID:  sched.RoomID,
					StartAt: currSlotStart,
					EndAt:   currSlotEnd,
				})

				currSlotStart = currSlotEnd
			}
		}

		currentDate = currentDate.Add(24 * time.Hour)
	}

	if len(slotsToCreate) == 0 {
		return nil
	}

	if err := s.repo.BulkCreate(ctx, slotsToCreate); err != nil {
		return fmt.Errorf("SlotService.GenerateSlots: %w", err)
	}

	return nil
}
