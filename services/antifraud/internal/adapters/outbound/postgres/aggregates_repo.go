package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Mazik-kun/mini-core/services/antifraud/internal/adapters/outbound/postgres/db"
)

type AggregatesRepo struct{ q *db.Queries }

func NewAggregatesRepo(q *db.Queries) *AggregatesRepo { return &AggregatesRepo{q: q} }

func (r *AggregatesRepo) GetDailyTotal(ctx context.Context, accountID uuid.UUID, day string) (int64, error) {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return 0, err
	}
	total, err := r.q.GetDailyTotal(ctx, db.GetDailyTotalParams{AccountID: accountID, Day: t})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil // счёт новый — сегодня переводов не было
	}
	return total, err
}

func (r *AggregatesRepo) UpsertDailyTotal(ctx context.Context, accountID uuid.UUID, day string, amount int64) error {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return err
	}
	return r.q.UpsertDailyAggregate(ctx, db.UpsertDailyAggregateParams{
		AccountID:   accountID,
		Day:         t,
		TotalAmount: amount,
	})
}