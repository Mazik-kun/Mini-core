package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Mazik-kun/mini-core/services/notification/internal/adapters/outbound/postgres/db"
	"github.com/Mazik-kun/mini-core/services/notification/internal/core/domain"
)

type Repo struct {
	q *db.Queries
}

func NewRepo(q *db.Queries) *Repo { return &Repo{q: q} }

func (r *Repo) Create(ctx context.Context, n domain.Notification) (domain.Notification, error) {
	row, err := r.q.CreateNotification(ctx, db.CreateNotificationParams{
		ID:              n.ID,
		EventID:         n.EventID,
		EventType:       n.EventType,
		RecipientUserID: n.RecipientUserID,
		Payload:         []byte(n.Payload),
		Status:          n.Status,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Notification{}, domain.ErrDuplicate
		}
		if isUniqueViolation(err) {
			return domain.Notification{}, domain.ErrDuplicate
		}
		return domain.Notification{}, err
	}
	return toDomain(row), nil
}

func (r *Repo) ClaimPending(ctx context.Context, limit int) ([]domain.Notification, error) {
	rows, err := r.q.ClaimPending(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	out := make([]domain.Notification, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomain(row))
	}
	return out, nil
}

func (r *Repo) MarkSent(ctx context.Context, id uuid.UUID) error {
	return r.q.MarkSent(ctx, id)
}

func (r *Repo) MarkFailed(ctx context.Context, id uuid.UUID, reason string) error {
	return r.q.MarkFailed(ctx, db.MarkFailedParams{
		ID:        id,
		LastError: pgtype.Text{String: reason, Valid: true},
	})
}

func (r *Repo) Reschedule(ctx context.Context, id uuid.UUID, reason string, availableAt time.Time) error {
	return r.q.Reschedule(ctx, db.RescheduleParams{
		ID:          id,
		LastError:   pgtype.Text{String: reason, Valid: true},
		AvailableAt: pgtype.Timestamptz{Time: availableAt, Valid: true},
	})
}

func (r *Repo) List(ctx context.Context, eventType, status string, limit, offset int32) ([]domain.Notification, error) {
	rows, err := r.q.ListNotifications(ctx, db.ListNotificationsParams{
		Column1: eventType,
		Column2: status,
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Notification, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomain(row))
	}
	return out, nil
}

func toDomain(x db.Notification) domain.Notification {
	var sentAt *time.Time
	if x.SentAt.Valid {
		t := x.SentAt.Time
		sentAt = &t
	}
	return domain.Notification{
		ID:              x.ID,
		EventID:         x.EventID,
		EventType:       x.EventType,
		RecipientUserID: x.RecipientUserID,
		Payload:         x.Payload,
		Status:          x.Status,
		Attempts:        int(x.Attempts),
		LastError:       x.LastError.String,
		CreatedAt:       x.CreatedAt.Time,
		SentAt:          sentAt,
	}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}