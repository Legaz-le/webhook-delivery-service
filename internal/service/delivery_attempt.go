package service

import (
	"context"

	"github.com/Legaz-le/webhook-service/internal/domain"
	"github.com/Legaz-le/webhook-service/internal/repository"
)

type DeliveryAttemptService struct {
	repo repository.DeliveryAttemptRepository
}

func NewDeliveryAttemptService(repo repository.DeliveryAttemptRepository) *DeliveryAttemptService {
	return &DeliveryAttemptService{repo: repo}
}

func (s *DeliveryAttemptService) Create(ctx context.Context, deliveryAttempt domain.DeliveryAttempt) (*domain.DeliveryAttempt, error) {
	return s.repo.Create(ctx, deliveryAttempt)
}

func (s *DeliveryAttemptService) GetByEventID(ctx context.Context, eventID int) ([]domain.DeliveryAttempt, error) {
	return  s.repo.GetByEventID(ctx, eventID)
}
