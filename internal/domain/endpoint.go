package domain

import "time"

type Endpoint struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	URL      string    `json:"url"`
	UserID   int       `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	IsActive bool      `json:"is_active"`
}
