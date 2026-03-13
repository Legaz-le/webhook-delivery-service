package postgres

import (
	"context"

	"github.com/Legaz-le/webhook-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresDeliveryAttemptRepository struct {
	db *pgxpool.Pool
}

func NewPostgresDeliveryAttemptRepository(db *pgxpool.Pool) *PostgresDeliveryAttemptRepository {
	return &PostgresDeliveryAttemptRepository{db: db}
}


func (r *PostgresDeliveryAttemptRepository) Create(ctx context.Context, deliveryAttempt domain.DeliveryAttempt) (*domain.DeliveryAttempt, error) {
	pool := r.db

	row := pool.QueryRow(ctx, "INSERT INTO delivery_attempts (event_id, status, response_code, attempt_number, next_retry_at) VALUES($1, $2, $3, $4, $5) RETURNING id, created_at",
		deliveryAttempt.EventID, deliveryAttempt.Status, deliveryAttempt.ResponseCode, deliveryAttempt.AttemptNumber, deliveryAttempt.NextRetryAt)

	err := row.Scan(&deliveryAttempt.ID, &deliveryAttempt.CreatedAt)

	if err != nil {
		return nil, err
	}
	return &deliveryAttempt, nil
}

func (r *PostgresDeliveryAttemptRepository) GetByEventID(ctx context.Context, eventID int) ([]domain.DeliveryAttempt, error) {
	pool := r.db

	row, err := pool.Query(ctx, "SELECT id, event_id, status, response_code, attempt_number, next_retry_at, created_at FROM delivery_attempts WHERE event_id = $1", eventID)

	if err != nil {
		return nil, err
	}

	defer row.Close()

	var deliveryAttempts []domain.DeliveryAttempt

	for row.Next() {
		deliveryAttempt := domain.DeliveryAttempt{}
		if err := row.Scan(&deliveryAttempt.ID, &deliveryAttempt.EventID, &deliveryAttempt.Status, &deliveryAttempt.ResponseCode, &deliveryAttempt.AttemptNumber,
			&deliveryAttempt.NextRetryAt, &deliveryAttempt.CreatedAt); err != nil {
			return nil, err
		}
		deliveryAttempts = append(deliveryAttempts, deliveryAttempt)
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return deliveryAttempts, nil
}
