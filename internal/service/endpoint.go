package service

import (
	"context"

	"github.com/Legaz-le/webhook-service/internal/domain"
	"github.com/Legaz-le/webhook-service/internal/repository"
)

type EndpointService struct {
	repo repository.EndpointRepository
}

func NewEndpointService(repo repository.EndpointRepository) *EndpointService {
	return &EndpointService{repo: repo}
}

func (s *EndpointService) Create(ctx context.Context, endpoint domain.Endpoint) (*domain.Endpoint, error) {
	return s.repo.Create(ctx, endpoint)
}

func (s *EndpointService) GetAll(ctx context.Context)([]domain.Endpoint, error) {
	return s.repo.GetAll(ctx)
}

func (s *EndpointService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *EndpointService) GetByID(ctx context.Context, id int) (*domain.Endpoint, error) {
	return s.repo.GetByID(ctx, id)
}