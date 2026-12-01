package grpcserver

import (
	"context"
	"errors"
	"log/slog"
	"strconv"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	afv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/antifraud/v1"
	commonv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/common/v1"
	"github.com/Mazik-kun/mini-core/services/antifraud/internal/core/app"
	"github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
)

type Server struct {
	afv1.UnimplementedAntifraudServiceServer
	checkUC  *app.CheckTransferUseCase
	listUC   *app.ListRulesUseCase
	updateUC *app.UpdateRuleUseCase
	log      *slog.Logger
}

func NewServer(c *app.CheckTransferUseCase, l *app.ListRulesUseCase, u *app.UpdateRuleUseCase, log *slog.Logger) *Server {
	return &Server{checkUC: c, listUC: l, updateUC: u, log: log}
}

func (s *Server) CheckTransfer(ctx context.Context, req *afv1.CheckTransferRequest) (*afv1.CheckTransferResponse, error) {
	from, err := uuid.Parse(req.FromAccountId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid from_account_id")
	}
	to, err := uuid.Parse(req.ToAccountId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid to_account_id")
	}
	if req.Amount == nil || req.Amount.Amount <= 0 {
		return nil, status.Error(codes.InvalidArgument, "amount required")
	}

	res, err := s.checkUC.Check(ctx, domain.CheckInput{
		FromAccountID: from,
		ToAccountID:   to,
		Amount:        req.Amount.Amount,
		Currency:      req.Amount.Currency,
		CustomerID:    parseUUIDOrNil(req.CustomerId),
	})
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &afv1.CheckTransferResponse{
		Verdict:   toVerdict(res.Verdict),
		Reasons:   res.Reasons,
		RiskScore: res.RiskScore,
	}, nil
}

func (s *Server) ListRules(ctx context.Context, req *afv1.ListRulesRequest) (*afv1.ListRulesResponse, error) {
	const (
		defaultLimit int32 = 50
		maxLimit     int32 = 100
	)
	limit := defaultLimit
	offset := int32(0)
	if req.Page != nil {
		if req.Page.PageSize > 0 && req.Page.PageSize <= maxLimit {
			limit = req.Page.PageSize
		}
		if req.Page.PageToken != "" {
			if n, err := strconv.Atoi(req.Page.PageToken); err == nil && n >= 0 {
				offset = int32(n)
			}
		}
	}

	items, total, err := s.listUC.List(ctx, limit, offset)
	if err != nil {
		return nil, toGRPCError(err)
	}

	out := make([]*afv1.Rule, 0, len(items))
	for _, r := range items {
		out = append(out, toProtoRule(r))
	}

	var nextToken string
	if int64(offset)+int64(len(items)) < total {
		nextToken = strconv.Itoa(int(offset) + len(items))
	}

	return &afv1.ListRulesResponse{
		Rules: out,
		Page:  &commonv1.PageResponse{NextPageToken: nextToken},
	}, nil
}

func (s *Server) UpdateRule(ctx context.Context, req *afv1.UpdateRuleRequest) (*afv1.Rule, error) {
	id, err := uuid.Parse(req.RuleId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid rule_id")
	}
	r, err := s.updateUC.Update(ctx, id, req.Enabled, req.ParamsJson)
	if err != nil {
		return nil, toGRPCError(err)
	}
	return toProtoRule(r), nil
}

func parseUUIDOrNil(s string) uuid.UUID {
	if s == "" {
		return uuid.Nil
	}
	id, _ := uuid.Parse(s)
	return id
}

func toGRPCError(err error) error {
	switch {
	case errors.Is(err, domain.ErrRuleNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrInvalidParams):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Errorf(codes.Internal, "internal: %v", err)
	}
}