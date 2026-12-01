package app

import (
    "context"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
)

type ListRulesUseCase struct{ rules domain.RuleRepository }

func NewListRulesUseCase(r domain.RuleRepository) *ListRulesUseCase { return &ListRulesUseCase{rules: r} }

func (uc *ListRulesUseCase) List(ctx context.Context, limit, offset int32) ([]domain.Rule, int64, error) {
    total, err := uc.rules.Count(ctx)
    if err != nil {
        return nil, 0, err
    }
    list, err := uc.rules.List(ctx, limit, offset)
    return list, total, err
}