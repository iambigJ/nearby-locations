package state

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

type StateService interface {
	List(ctx context.Context) ([]State, error)
	GetByID(ctx context.Context, id string) (*State, error)
	Create(ctx context.Context, input CreateStateInput) (*State, error)
	Update(ctx context.Context, id string, input UpdateStateInput) (*State, error)
	Delete(ctx context.Context, id string) error
}

type stateService struct {
	repo StateRepository
	log  *slog.Logger
}

func NewStateService(repo StateRepository, log *slog.Logger) StateService {
	return &stateService{
		repo: repo,
		log: log.With(
			slog.String("layer", "service"),
			slog.String("component", "state_service"),
		),
	}
}

func (s *stateService) List(ctx context.Context) ([]State, error) {
	s.log.Debug("listing all states")
	return s.repo.List(ctx)
}

func (s *stateService) GetByID(ctx context.Context, id string) (*State, error) {
	s.log.Debug("get by id", slog.String("id", id))
	return s.repo.GetByID(ctx, id)
}

func (s *stateService) Create(ctx context.Context, input CreateStateInput) (*State, error) {
	now := time.Now()
	st := State{
		ID:        uuid.New().String(),
		Name:      input.Name,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.log.Info("state.service: creating state", slog.String("id", st.ID), slog.String("name", st.Name))
	s.log.Info("creating state", slog.String("id", st.ID), slog.String("name", st.Name))
	if err := s.repo.Create(ctx, st); err != nil {
		s.log.Error("create failed", slog.String("id", st.ID), slog.String("error", err.Error()))
		return nil, err
	}
	return &st, nil
}

func (s *stateService) Update(ctx context.Context, id string, input UpdateStateInput) (*State, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.Name != nil {
		existing.Name = *input.Name
	}
	existing.UpdatedAt = time.Now()
	s.log.Info("state.service: updating state", slog.String("id", id))
	s.log.Info("updating state", slog.String("id", id))
	if err := s.repo.Update(ctx, *existing); err != nil {
		s.log.Error("update failed", slog.String("id", id), slog.String("error", err.Error()))
		return nil, err
	}
	return existing, nil
}

func (s *stateService) Delete(ctx context.Context, id string) error {
	s.log.Info("state.service: deleting state", slog.String("id", id))
	if err := s.repo.Delete(ctx, id); err != nil {
		s.log.Error("state.service: delete failed", slog.String("id", id), slog.String("error", err.Error()))
		return err
	}
	return nil
}
