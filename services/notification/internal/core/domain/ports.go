package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, n Notification) (Notification, error)
	ClaimPending(ctx context.Context, limit int) ([]Notification, error)
	MarkSent(ctx context.Context, id uuid.UUID) error
	MarkFailed(ctx context.Context, id uuid.UUID, reason string) error
	Reschedule(ctx context.Context, id uuid.UUID, reason string, availableAt time.Time) error
	List(ctx context.Context, eventType, status string, limit, offset int32) ([]Notification, error)
}

type DLQPublisher interface {
	Publish(ctx context.Context, n Notification, reason string) error
}

type Sender interface {
	Send(ctx context.Context, n Notification) error
}