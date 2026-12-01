package domain

import (
    "context"
    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
)

type RuleRepository interface {
    ListEnabled(ctx context.Context) ([]Rule, error)
    List(ctx context.Context, limit, offset int32) ([]Rule, error)
    Count(ctx context.Context) (int64, error)
    GetByID(ctx context.Context, id uuid.UUID) (Rule, error)
    Update(ctx context.Context, id uuid.UUID, enabled bool, params []byte) (Rule, error)
}

type CheckRepository interface {
    Create(ctx context.Context, c Check) (Check, error)
}

type AggregatesRepository interface {
    GetDailyTotal(ctx context.Context, accountID uuid.UUID, day string) (int64, error)
    UpsertDailyTotal(ctx context.Context, accountID uuid.UUID, day string, amount int64) error
}

type VelocityCounter interface {
    // Incr инкрементит счётчик в окне window и возвращает новое значение.
    Incr(ctx context.Context, key string, windowSec int) (int64, error)
}

type TXManager interface {
    InTx(ctx context.Context, fn func(tx pgx.Tx) error) error
}