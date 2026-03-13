package repository

import (
	"context"

	"github.com/Legaz-le/webhook-service/internal/domain"
)


type DeliveryAttemptRepository interface {
	Create(ctx context.Context, attempt domain.DeliveryAttempt)(*domain.DeliveryAttempt, error)
	GetByEventID(ctx context.Context, eventID int)([]domain.DeliveryAttempt, error)
}