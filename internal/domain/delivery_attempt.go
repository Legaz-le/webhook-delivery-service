package domain

import "time"

type DeliveryAttempt struct {
	ID            int       `json:"id"`
	EventID       int       `json:"event_id"`
	Status        string    `json:"status"`
	ResponseCode  int       `json:"response_code"`
	AttemptNumber int       `json:"attempt_number"`
	NextRetryAt   time.Time `json:"next_retry_at"`
	CreatedAt     time.Time `json:"created_at"`
}
