package rules

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
)

type Velocity struct {
	params struct {
		MaxCount  int `json:"max_count"`
		WindowSec int `json:"window_sec"`
	}
	counter domain.VelocityCounter
}

func NewVelocity(raw json.RawMessage, counter domain.VelocityCounter) (*Velocity, error) {
	v := &Velocity{counter: counter}
	if err := json.Unmarshal(raw, &v.params); err != nil {
		return nil, fmt.Errorf("velocity params: %w", err)
	}
	return v, nil
}

func (*Velocity) Name() string { return string(domain.RuleVelocity) }

func (v *Velocity) Check(ctx context.Context, in domain.CheckInput) (domain.RuleResult, error) {
	key := fmt.Sprintf("velocity:%s", in.FromAccountID.String())
	cnt, err := v.counter.Incr(ctx, key, v.params.WindowSec)
	if err != nil {
		return domain.RuleResult{}, fmt.Errorf("velocity incr: %w", err)
	}
	if cnt > int64(v.params.MaxCount) {
		return domain.RuleResult{
			Triggered: true,
			Reason:    fmt.Sprintf("velocity %d > %d in %ds", cnt, v.params.MaxCount, v.params.WindowSec),
		}, nil
	}
	return domain.RuleResult{}, nil
}