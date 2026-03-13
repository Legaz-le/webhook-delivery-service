package service

import (
	"context"

	"github.com/Legaz-le/webhook-service/internal/domain"
	"github.com/Legaz-le/webhook-service/internal/repository"
)

type EventService struct {
	repo repository.EventRepository
}

func NewEventService(repo repository.EventRepository) *EventService {
	return &EventService{repo: repo}
}

func (s *EventService) Create(ctx context.Context, event domain.Event) (*domain.Event, error) {
	return s.repo.Create(ctx, event)
}

func (s *EventService) GetAll(ctx context.Context) ([]domain.Event, error) {
	return s.repo.GetAll(ctx)
}

func (s *EventService) GetByID(ctx context.Context, id int) (*domain.Event, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *EventService) UpdateStatus(ctx context.Context, id int, status string) error {
	return s.repo.UpdateStatus(ctx, id, status)
}


