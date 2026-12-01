package app

import (
    "context"
    "encoding/json"
    "fmt"
    "log/slog"

    "github.com/google/uuid"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/core/app/rules"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
)

type CheckTransferUseCase struct {
    rules domain.RuleRepository
    checks domain.CheckRepository
    counter domain.VelocityCounter
    aggregates domain.AggregatesRepository
    log *slog.Logger
}

func NewCheckTransferUseCase(
    rules domain.RuleRepository,
    checks domain.CheckRepository,
    counter domain.VelocityCounter,
    aggregates domain.AggregatesRepository,
    log *slog.Logger,
) *CheckTransferUseCase {
    return &CheckTransferUseCase{rules: rules, checks: checks, counter: counter, aggregates: aggregates, log: log}
}

func (uc *CheckTransferUseCase) Check(ctx context.Context, in domain.CheckInput) (domain.CheckResult, error) {
    enabled, err := uc.rules.ListEnabled(ctx)
    if err != nil {
        return domain.CheckResult{}, fmt.Errorf("list rules: %w", err)
    }

    reasons := make([]string, 0)
    for _, r := range enabled {
        evaluator, err := uc.buildEvaluator(r)
        if err != nil {
            uc.log.Warn("skip invalid rule", "name", r.Name, "err", err)
            continue
        }
        res, err := evaluator.Check(ctx, in)
        if err != nil {
            return domain.CheckResult{}, fmt.Errorf("rule %s: %w", r.Name, err)
        }
        if res.Triggered {
            reasons = append(reasons, r.Name)
        }
    }

    verdict := domain.VerdictAllow
    if len(reasons) > 0 {
        verdict = domain.VerdictDeny
    }
    risk := float64(len(reasons)) / float64(len(enabled)+1)

    _, err = uc.checks.Create(ctx, domain.Check{
        ID:             uuid.New(),
        FromAccountID:  in.FromAccountID,
        ToAccountID:    in.ToAccountID,
        Amount:         in.Amount,
        Currency:       in.Currency,
        Verdict:        verdict,
        TriggeredRules: reasons,
    })
    if err != nil {
        return domain.CheckResult{}, fmt.Errorf("save check: %w", err)
    }

    return domain.CheckResult{Verdict: verdict, Reasons: reasons, RiskScore: risk}, nil
}

func (uc *CheckTransferUseCase) buildEvaluator(r domain.Rule) (domain.RuleEvaluator, error) {
    switch r.Name {
    case string(domain.RuleSingleLimit):
        return rules.NewSingleLimit(json.RawMessage(r.Params))
    case string(domain.RuleSelfTransfer):
        return rules.NewSelfTransfer(json.RawMessage(r.Params))
    case string(domain.RuleVelocity):
        return rules.NewVelocity(json.RawMessage(r.Params), uc.counter)
    case string(domain.RuleDailyLimit):
        return rules.NewDailyLimit(json.RawMessage(r.Params), uc.aggregates)
    default:
        return nil, fmt.Errorf("unknown rule %q", r.Name)
    }
}