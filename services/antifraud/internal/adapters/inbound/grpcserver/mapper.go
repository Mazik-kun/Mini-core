package grpcserver

import (
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
    commonv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/common/v1"
    afv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/antifraud/v1"
)

func toVerdict(v domain.Verdict) afv1.Verdict {
    switch v {
    case domain.VerdictAllow: return afv1.Verdict_VERDICT_ALLOW
    case domain.VerdictDeny:  return afv1.Verdict_VERDICT_DENY
    default:                  return afv1.Verdict_VERDICT_UNSPECIFIED
    }
}

func toProtoRule(r domain.Rule) *afv1.Rule {
    return &afv1.Rule{
        RuleId:      r.ID.String(),
        Name:        r.Name,
        Enabled:     r.Enabled,
        ParamsJson:  string(r.Params),
    }
}

func toMoney(amount int64, currency string) *commonv1.Money {
    return &commonv1.Money{Amount: amount, Currency: currency}
}