package postgres

import (
	"context"
	"errors"

	"github.com/Legaz-le/webhook-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresEventRepository struct {
	db *pgxpool.Pool
}

func NewPostgresEventRepository(db *pgxpool.Pool) *PostgresEventRepository {
	return &PostgresEventRepository{db: db}
}

var ErrEventNotFound = errors.New("Event not found")

func (r *PostgresEventRepository) Create(ctx context.Context, event domain.Event) (*domain.Event, error) {
	pool := r.db

	row := pool.QueryRow(ctx, "INSERT INTO events (type, endpoint_id, payload, status) VALUES($1, $2, $3, $4) RETURNING id, created_at",
		event.Type, event.EndpointID, event.Payload, event.Status)

	err := row.Scan(&event.ID, &event.CreatedAt)

	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *PostgresEventRepository) GetAll(ctx context.Context) ([]domain.Event, error) {
	pool := r.db

	row, err := pool.Query(ctx, "SELECT id, type, endpoint_id, payload, status, created_at FROM events")

	if err != nil {
		return nil, err
	}

	defer row.Close()

	var events []domain.Event

	for row.Next() {
		event := domain.Event{}
		if err := row.Scan(&event.ID, &event.Type, &event.EndpointID, &event.Payload, &event.Status,
			&event.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, event)
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func (r *PostgresEventRepository) UpdateStatus(ctx context.Context, id int, status string) error {
	_, err := r.db.Exec(ctx, "UPDATE events SET status = $1 WHERE id = $2", status, id)
	return err
}

func (r *PostgresEventRepository) GetByID(ctx context.Context, id int) (*domain.Event, error) {
	pool := r.db

	result := pool.QueryRow(ctx, "SELECT id, type, endpoint_id, payload, status, created_at FROM events WHERE id = $1", id)

	event := domain.Event{}
	err := result.Scan(&event.ID, &event.Type, &event.EndpointID, &event.Payload, &event.Status,
		&event.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEventNotFound
		}
		return nil, err
	}

	return &event, nil

}
