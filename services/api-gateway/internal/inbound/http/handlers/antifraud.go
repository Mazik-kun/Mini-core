package handlers

import (
	"net/http"

	"google.golang.org/grpc/codes"

	afv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/antifraud/v1"
	"github.com/Mazik-kun/mini-core/pkg/roles"
	"github.com/Mazik-kun/mini-core/services/api-gateway/internal/inbound/http/apierr"
	"github.com/Mazik-kun/mini-core/services/api-gateway/internal/port"
	"github.com/Mazik-kun/mini-core/services/api-gateway/internal/reqctx"
)

type Antifraud struct {
	client port.AntifraudClient
}

func NewAntifraud(c port.AntifraudClient) *Antifraud {
	return &Antifraud{client: c}
}

func (h *Antifraud) ListRules(w http.ResponseWriter, r *http.Request) {
	claims, ok := reqctx.Claims(r.Context())
	if !ok || (claims.Role != roles.RoleOfficer && claims.Role != roles.RoleAdmin) {
		apierr.WriteStatus(w, r, codes.PermissionDenied, "officer only")
		return
	}

	resp, err := h.client.ListRules(r.Context(), &afv1.ListRulesRequest{})
	respondProtoJSON(w, r, resp, err)
}

func (h *Antifraud) UpdateRule(w http.ResponseWriter, r *http.Request) {
	claims, ok := reqctx.Claims(r.Context())
	if !ok || (claims.Role != roles.RoleOfficer && claims.Role != roles.RoleAdmin) {
		apierr.WriteStatus(w, r, codes.PermissionDenied, "officer only")
		return
	}

	ruleID := r.PathValue("rule_id")
	if ruleID == "" {
		apierr.WriteStatus(w, r, codes.InvalidArgument, "rule_id required")
		return
	}

	var req afv1.UpdateRuleRequest
	if !parseProtoJSON(w, r, &req) {
		return
	}
	req.RuleId = ruleID

	resp, err := h.client.UpdateRule(r.Context(), &req)
	respondProtoJSON(w, r, resp, err)
}