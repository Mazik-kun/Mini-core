package rules

import (
    "context"
    "encoding/json"
    "fmt"
    "time"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
)

type DailyLimit struct {
    params struct{ MaxAmount int64 `json:"max_amount"` }
    agg    domain.AggregatesRepository
}

func NewDailyLimit(raw json.RawMessage, agg domain.AggregatesRepository) (*DailyLimit, error) {
    d := &DailyLimit{agg: agg}
    if err := json.Unmarshal(raw, &d.params); err != nil {
        return nil, fmt.Errorf("daily_limit params: %w", err)
    }
    return d, nil
}
func (*DailyLimit) Name() string { return string(domain.RuleDailyLimit) }
func (d *DailyLimit) Check(ctx context.Context, in domain.CheckInput) (domain.RuleResult, error) {
    day := time.Now().UTC().Format("2006-01-02")
    total, err := d.agg.GetDailyTotal(ctx, in.FromAccountID, day)
    if err != nil {
        return domain.RuleResult{}, fmt.Errorf("daily total: %w", err)
    }
    if total+in.Amount > d.params.MaxAmount {
        return domain.RuleResult{
            Triggered: true,
            Reason:    fmt.Sprintf("daily total %d + %d > %d", total, in.Amount, d.params.MaxAmount),
        }, nil
    }
    return domain.RuleResult{}, nil
}