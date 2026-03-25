package room

import (
	"context"
	"fmt"

	roomrepo "github.com/avito-internships/test-backend-1-ocenb/internal/repos/room"
	"github.com/avito-internships/test-backend-1-ocenb/internal/storage/transactor"
)

type Repo interface {
	Create(ctx context.Context, name string, description *string, capacity *int) (*roomrepo.Room, error)
	List(ctx context.Context) ([]roomrepo.Room, error)
}

type Service struct {
	repo Repo
	tm   *transactor.Manager
}

func New(repo Repo, tm *transactor.Manager) *Service {
	return &Service{
		repo: repo,
		tm:   tm,
	}
}

func (s *Service) Create(ctx context.Context, name string, description *string, capacity *int) (*roomrepo.Room, error) {
	var room *roomrepo.Room
	err := s.tm.Run(ctx, func(ctxTx context.Context) error {
		var err error
		room, err = s.repo.Create(ctxTx, name, description, capacity)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("RoomService.Create: %w", err)
	}
	return room, nil
}

func (s *Service) List(ctx context.Context) ([]roomrepo.Room, error) {
	rooms, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("RoomService.List: %w", err)
	}
	return rooms, nil
}
