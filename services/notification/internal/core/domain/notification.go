package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	StatusPending = "PENDING"
	StatusSent    = "SENT"
	StatusFailed  = "FAILED"
)

type Notification struct {
	ID              uuid.UUID
	EventID         string
	EventType       string
	RecipientUserID uuid.UUID
	Payload         json.RawMessage
	Status          string
	Attempts        int
	LastError       string
	CreatedAt       time.Time
	SentAt          *time.Time
}

type RetryPolicy struct {
	MaxAttempts int
	Backoff     func(attempt int) time.Duration
}

func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxAttempts: 5,
		Backoff: func(a int) time.Duration {
			if a < 1 {
				a = 1
			}
			return time.Duration(1<<uint(a-1)) * time.Second // 1,2,4,8,16
		},
	}
}