package repository

import (
	"context"

	"github.com/Legaz-le/webhook-service/internal/domain"
)


type EndpointRepository interface {
	Create(ctx context.Context, endpoint domain.Endpoint)(*domain.Endpoint, error)
	GetAll(ctx context.Context)([]domain.Endpoint, error)
	Delete(ctx context.Context, id int) error
	GetByID(ctx context.Context, id int) (*domain.Endpoint, error)
} 