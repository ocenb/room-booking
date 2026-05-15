package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/ocenb/room-booking/internal/logger/logattr"
	schedulerepo "github.com/ocenb/room-booking/internal/repos/schedule"
)

type ScheduleRepo interface {
	ListAll(ctx context.Context) ([]schedulerepo.Schedule, error)
	ListPaginated(ctx context.Context, limit, offset int) ([]schedulerepo.Schedule, error)
}

type SlotService interface {
	GenerateSlots(ctx context.Context, sched *schedulerepo.Schedule, fromDate, toDate time.Time) error
}

type SlotGenerator struct {
	scheduleRepo ScheduleRepo
	slotService  SlotService
	genDaysAhead int
	interval     time.Duration
	log          *slog.Logger
}

func NewSlotGenerator(
	scheduleRepo ScheduleRepo,
	slotService SlotService,
	genDaysAhead int,
	interval time.Duration,
	log *slog.Logger,
) *SlotGenerator {
	return &SlotGenerator{
		scheduleRepo: scheduleRepo,
		slotService:  slotService,
		genDaysAhead: genDaysAhead,
		interval:     interval,
		log:          log.With(slog.String("component", "slot_generator")),
	}
}

func (w *SlotGenerator) Run(ctx context.Context) {
	w.log.Info("starting slot generator worker",
		slog.Int("gen_days_ahead", w.genDaysAhead),
		slog.Duration("interval", w.interval),
	)

	w.generate(ctx)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.log.Info("slot generator worker stopped")
			return
		case <-ticker.C:
			w.generate(ctx)
		}
	}
}

func (w *SlotGenerator) generate(ctx context.Context) {
	w.log.Info("generating slots for all schedules via batching")

	now := time.Now().UTC()
	startDate := now
	endDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Add(time.Duration(w.genDaysAhead) * 24 * time.Hour)

	var generated, failed int
	const batchSize = 100
	offset := 0

	for {
		schedules, err := w.scheduleRepo.ListPaginated(ctx, batchSize, offset)
		if err != nil {
			w.log.Error("failed to list schedules", logattr.Err(err))
			return
		}

		if len(schedules) == 0 {
			break
		}

		for i := range schedules {
			if err := w.slotService.GenerateSlots(ctx, &schedules[i], startDate, endDate); err != nil {
				w.log.Error("failed to generate slots for schedule",
					slog.String("schedule_id", schedules[i].ID.String()),
					slog.String("room_id", schedules[i].RoomID.String()),
					logattr.Err(err),
				)
				failed++
				continue
			}
			generated++
		}

		offset += len(schedules)
	}

	w.log.Info("slot generation completed",
		slog.Int("total_schedules", generated+failed),
		slog.Int("generated", generated),
		slog.Int("failed", failed),
	)
}
