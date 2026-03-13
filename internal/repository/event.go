package repository

import (
	"context"

	"github.com/Legaz-le/webhook-service/internal/domain"
)

type EventRepository interface {
	Create(ctx context.Context, event domain.Event) (*domain.Event, error)
	GetAll(ctx context.Context) ([]domain.Event, error)
	GetByID(ctx context.Context, id int) (*domain.Event, error)
	UpdateStatus(ctx context.Context, id int, status string) error
}
