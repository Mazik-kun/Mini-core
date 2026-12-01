package redis

import (
    "context"
    "fmt"
    "time"
    "github.com/redis/go-redis/v9"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
)

type Velocity struct{ cli *redis.Client }
func NewVelocity(cli *redis.Client) *Velocity { return &Velocity{cli: cli} }

func (v *Velocity) Incr(ctx context.Context, key string, windowSec int) (int64, error) {
    pipe := v.cli.TxPipeline()
    incr := pipe.Incr(ctx, key)
    pipe.Expire(ctx, key, time.Duration(windowSec)*time.Second)
    if _, err := pipe.Exec(ctx); err != nil {
        return 0, fmt.Errorf("velocity incr: %w", err)
    }
    return incr.Val(), nil
}

var _ domain.VelocityCounter = (*Velocity)(nil)