package postgres

import (
	"context"
	"errors"

	"github.com/Legaz-le/webhook-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresEndpointRepository struct {
	db *pgxpool.Pool
}

func NewPostgresEndpointRepository(db *pgxpool.Pool) *PostgresEndpointRepository {
	return &PostgresEndpointRepository{db: db}
}

var ErrEndpointNotFound = errors.New("endpoint not found")

func (r *PostgresEndpointRepository) Create(ctx context.Context, endpoint domain.Endpoint) (*domain.Endpoint, error) {
	pool := r.db

	row := pool.QueryRow(ctx, "INSERT INTO endpoints (name, url, user_id, is_active) VALUES($1, $2, $3, $4) RETURNING id, created_at",
		endpoint.Name, endpoint.URL, endpoint.UserID, endpoint.IsActive)

	err := row.Scan(&endpoint.ID, &endpoint.CreatedAt)

	if err != nil {
		return nil, err
	}
	return &endpoint, nil
}

func (r *PostgresEndpointRepository) GetAll(ctx context.Context) ([]domain.Endpoint, error) {
	pool := r.db

	row, err := pool.Query(ctx, "SELECT id, name, url, user_id, is_active, created_at FROM endpoints")

	if err != nil {
		return nil, err
	}

	defer row.Close()

	var endpoints []domain.Endpoint

	for row.Next() {
		endpoint := domain.Endpoint{}
		if err := row.Scan(&endpoint.ID, &endpoint.Name, &endpoint.URL, &endpoint.UserID, &endpoint.IsActive,
			&endpoint.CreatedAt); err != nil {
			return nil, err
		}
		endpoints = append(endpoints, endpoint)
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return endpoints, nil
}

func (r *PostgresEndpointRepository) Delete(ctx context.Context, id int) error {
	pool := r.db

	result, err := pool.Exec(ctx, "DELETE FROM endpoints WHERE id = $1", id)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrEndpointNotFound
	}

	return nil

}

func (r *PostgresEndpointRepository) GetByID(ctx context.Context, id int) (*domain.Endpoint, error) {
	pool := r.db

	result := pool.QueryRow(ctx, "SELECT id, name, url, user_id, is_active, created_at FROM endpoints WHERE id = $1", id)

	endpoint := domain.Endpoint{}
	err := result.Scan(&endpoint.ID, &endpoint.Name, &endpoint.URL, &endpoint.UserID, &endpoint.IsActive,
		&endpoint.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEventNotFound
		}
		return nil, err
	}

	return &endpoint, nil

}
