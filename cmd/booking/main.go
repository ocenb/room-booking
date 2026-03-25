package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/avito-internships/test-backend-1-ocenb/internal/clients/conference"
	"github.com/avito-internships/test-backend-1-ocenb/internal/config"
	"github.com/avito-internships/test-backend-1-ocenb/internal/handler"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger/logattr"
	authrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/auth"
	bookingrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/booking"
	roomrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/room"
	schedulerepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/schedule"
	slotrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/slot"
	"github.com/avito-internships/test-backend-1-ocenb/internal/server"
	authservice "github.com/avito-internships/test-backend-1-ocenb/internal/services/auth"
	bookingservice "github.com/avito-internships/test-backend-1-ocenb/internal/services/booking"
	roomservice "github.com/avito-internships/test-backend-1-ocenb/internal/services/room"
	scheduleservice "github.com/avito-internships/test-backend-1-ocenb/internal/services/schedule"
	slotservice "github.com/avito-internships/test-backend-1-ocenb/internal/services/slot"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/migrator"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/postgres"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
	"github.com/avito-internships/test-backend-1-ocenb/internal/worker"
	"github.com/avito-internships/test-backend-1-ocenb/migrations"
)

func main() {
	os.Exit(run())
}

func run() int {
	cfg := config.MustLoad()
	log := logger.New(cfg.Log.Level, cfg.Log.Handler, cfg.Environment)
	slog.SetDefault(log)

	defer log.Info("app stopped")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	err := func() error {
		log.Info("connecting to database for migrations",
			slog.String("host", cfg.Postgres.Host),
			slog.String("port", cfg.Postgres.Port),
			slog.String("database", cfg.Postgres.Name),
		)
		migrateCtx, migrateCancel := context.WithTimeout(ctx, cfg.DBConnectTimeout)
		defer migrateCancel()
		migrate, err := migrator.New(migrateCtx, cfg.Postgres.DSN, migrations.FS, logger.NewSlogAdapter(log))
		if err != nil {
			return err
		}
		defer func() {
			if err := migrate.Close(); err != nil {
				log.Error("failed to close migrate connection", logattr.Err(err))
			}
		}()

		log.Info("running migrations")
		if err := migrate.Up(); err != nil {
			return err
		}
		log.Info("migrations completed successfully")
		return nil
	}()
	if err != nil {
		log.Error("initialization failed", logattr.Err(err))
		return 1
	}

	log.Info("connecting to database",
		slog.String("host", cfg.Postgres.Host),
		slog.String("port", cfg.Postgres.Port),
		slog.String("database", cfg.Postgres.Name),
	)
	connectCtx, connectCancel := context.WithTimeout(ctx, cfg.DBConnectTimeout)
	defer connectCancel()
	pool, err := postgres.NewPool(connectCtx, cfg.Postgres)
	if err != nil {
		log.Error("initialization failed", logattr.Err(err))
		return 1
	}
	defer pool.Close()

	tm := transactor.New(pool)

	authRepo := authrepo.New(tm)
	roomRepo := roomrepo.New(tm)
	scheduleRepo := schedulerepo.New(tm)
	slotRepo := slotrepo.New(tm)
	bookingRepo := bookingrepo.New(tm)

	confService := conference.NewClient(cfg.Conference.BaseURL, conference.RetryConfig{
		MaxRetries: cfg.Conference.MaxRetries,
		BaseDelay:  cfg.Conference.BaseDelay,
		MaxDelay:   cfg.Conference.MaxDelay,
		Timeout:    cfg.Conference.Timeout,
	})

	authService := authservice.New(authRepo, tm, cfg.Auth.JWTSecret, cfg.Auth.JWTExpiration,
		cfg.Auth.BcryptCost, cfg.DummyUserUUID, cfg.DummyAdminUUID)
	roomService := roomservice.New(roomRepo, tm)
	slotService := slotservice.New(slotRepo)
	scheduleService := scheduleservice.New(scheduleRepo, slotService, tm, cfg.SlotGenerationDays)
	bookingService := bookingservice.New(bookingRepo, slotRepo, confService, tm)

	secHandler := handler.NewSecurity(authService, log)
	apiHandler := handler.New(authService, roomService, scheduleService, slotService, bookingService)

	httpServer, err := server.New(apiHandler, secHandler, log, cfg.Server)
	if err != nil {
		log.Error("failed to create server", logattr.Err(err))
		return 1
	}

	slotGen := worker.NewSlotGenerator(scheduleRepo, slotService, cfg.SlotGenerationDays, 24*time.Hour, log)
	go slotGen.Run(ctx)

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- httpServer.Start()
	}()

	var serverErr error
	select {
	case serverErr = <-serverErrors:
		if serverErr != nil {
			log.Error("server crashed", logattr.Err(serverErr))
		} else {
			log.Error("server stopped unexpectedly")
		}
	case <-ctx.Done():
		log.Info("received shutdown signal")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer shutdownCancel()

	shutdownErr := httpServer.Stop(shutdownCtx)
	if shutdownErr != nil {
		log.Error("HTTP server shutdown error", logattr.Err(shutdownErr))
	}

	if shutdownErr != nil || serverErr != nil {
		return 1
	}
	return 0
}
