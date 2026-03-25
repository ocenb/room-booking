package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/avito-internships/test-backend-1-ocenb/internal/config"
	"github.com/avito-internships/test-backend-1-ocenb/internal/domain/errs"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger/logattr"
	authrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/auth"
	roomrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/room"
	schedulerepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/schedule"
	slotrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/slot"
	authservice "github.com/avito-internships/test-backend-1-ocenb/internal/services/auth"
	roomservice "github.com/avito-internships/test-backend-1-ocenb/internal/services/room"
	scheduleservice "github.com/avito-internships/test-backend-1-ocenb/internal/services/schedule"
	slotservice "github.com/avito-internships/test-backend-1-ocenb/internal/services/slot"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/postgres"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
)

func main() {
	os.Exit(run())
}

func run() int {
	cfg := config.MustLoad()
	log := logger.New(cfg.Log.Level, cfg.Log.Handler, cfg.Environment)
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Info("connecting to database for seeding...")
	connectCtx, connectCancel := context.WithTimeout(ctx, cfg.DBConnectTimeout)
	defer connectCancel()

	pool, err := postgres.NewPool(connectCtx, cfg.Postgres)
	if err != nil {
		log.Error("failed to connect to db", logattr.Err(err))
		return 1
	}
	defer pool.Close()

	tm := transactor.New(pool)

	authRepo := authrepo.New(tm)
	roomRepo := roomrepo.New(tm)
	scheduleRepo := schedulerepo.New(tm)
	slotRepo := slotrepo.New(tm)

	authService := authservice.New(authRepo, tm, cfg.Auth.JWTSecret, cfg.Auth.JWTExpiration,
		cfg.Auth.BcryptCost, cfg.DummyUserUUID, cfg.DummyAdminUUID)
	roomService := roomservice.New(roomRepo, tm)
	slotService := slotservice.New(slotRepo)
	scheduleService := scheduleservice.New(scheduleRepo, slotService, tm, cfg.SlotGenerationDays)

	log.Info("seeding users...")
	if err := seedUsers(ctx, authService, log); err != nil {
		log.Error("failed to seed users", logattr.Err(err))
		return 1
	}

	log.Info("seeding rooms and schedules...")
	if err := seedRoomsAndSchedules(ctx, roomService, scheduleService, log); err != nil {
		log.Error("failed to seed rooms and schedules", logattr.Err(err))
		return 1
	}

	log.Info("database seeded successfully!")
	return 0
}

func seedUsers(ctx context.Context, authSvc *authservice.Service, log *slog.Logger) error {
	users := []struct {
		email    string
		password string
		role     authrepo.Role
	}{
		{"admin@booking.local", "admin", authrepo.RoleAdmin},
		{"user1@booking.local", "user1", authrepo.RoleUser},
		{"user2@booking.local", "user2", authrepo.RoleUser},
	}

	for _, u := range users {
		_, err := authSvc.Register(ctx, u.email, u.password, u.role)
		if err != nil {
			if errors.Is(err, errs.ErrEmailAlreadyExists) {
				log.Info("user already exists, skipping", slog.String("email", u.email))
				continue
			}
			return fmt.Errorf("register user %s: %w", u.email, err)
		}
		log.Info("created user", slog.String("email", u.email))
	}

	return nil
}

func seedRoomsAndSchedules(
	ctx context.Context,
	roomSvc *roomservice.Service,
	scheduleSvc *scheduleservice.Service,
	log *slog.Logger,
) error {
	rooms := []struct {
		name     string
		desc     string
		capacity int
		days     []int
		start    string
		end      string
	}{
		{
			name:     "Meeting 1",
			desc:     "Meeting 1 desc",
			capacity: 10,
			days:     []int{1, 2, 3, 4, 5}, // Mon - Fri
			start:    "10:00",
			end:      "18:00",
		},
		{
			name:     "Meeting 2",
			desc:     "Meeting 2 desc",
			capacity: 50,
			days:     []int{1, 3, 5}, // Mon, Wed, Fri
			start:    "09:00",
			end:      "15:00",
		},
		{
			name:     "Meeting 3",
			desc:     "Meeting 3 desc",
			capacity: 4,
			days:     []int{1, 2, 3, 4, 5, 6, 7}, // Every day
			start:    "08:00",
			end:      "20:00",
		},
	}

	for _, rt := range rooms {
		// Create room
		room, err := roomSvc.Create(ctx, rt.name, &rt.desc, &rt.capacity)
		if err != nil {
			log.Info("failed to create room (possibly already exists, skipping schedule logic)", slog.String("name", rt.name), logattr.Err(err))
			continue
		}
		log.Info("created room", slog.String("name", room.Name), slog.String("id", room.ID.String()))

		// Create schedule for room (and automatically generate slots for 14 days)
		sched, err := scheduleSvc.Create(ctx, room.ID, rt.days, rt.start, rt.end)
		if err != nil {
			if errors.Is(err, errs.ErrScheduleExists) {
				log.Info("schedule already exists for room", slog.String("room", rt.name))
				continue
			}
			return fmt.Errorf("create schedule for room %s: %w", rt.name, err)
		}
		log.Info("created schedule", slog.String("room_id", sched.RoomID.String()))
	}

	return nil
}
