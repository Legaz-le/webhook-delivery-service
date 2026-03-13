package domain

import "time"

type Event struct {
	ID         int       `json:"id"`
	Type       string    `json:"type"`
	EndpointID int       `json:"endpoint_id"`
	Payload    string    `json:"payload"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}
