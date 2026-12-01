package handlers

import (
	"net/http"

	accountv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/account/v1"
	ledgerv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/ledger/v1"
	"github.com/Mazik-kun/mini-core/pkg/roles"
	"github.com/Mazik-kun/mini-core/services/api-gateway/internal/inbound/http/apierr"
	"github.com/Mazik-kun/mini-core/services/api-gateway/internal/port"
	"github.com/Mazik-kun/mini-core/services/api-gateway/internal/reqctx"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
)

type Account struct {
	client       port.AccountClient
	ledgerClient port.LedgerClient
}

func NewAccount(c port.AccountClient, lc port.LedgerClient) *Account {
	return &Account{client: c, ledgerClient: lc}
}

func (h *Account) OpenAccount(w http.ResponseWriter, r *http.Request) {
	customerID, ok := customerIDFromClaims(w, r)
	if !ok {
		return
	}

	var req accountv1.OpenAccountRequest
	if !parseProtoJSON(w, r, &req) {
		return
	}
	req.CustomerId = customerID // IDOR-защита: открываем счет только себе

	resp, err := h.client.OpenAccount(r.Context(), &req)
	respondProtoJSON(w, r, resp, err)
}

func (h *Account) ListMyAccounts(w http.ResponseWriter, r *http.Request) {
	customerID, ok := customerIDFromClaims(w, r)
	if !ok {
		return
	}

	resp, err := h.client.ListAccounts(r.Context(), &accountv1.ListAccountsRequest{
		CustomerId: customerID,
	})
	respondProtoJSON(w, r, resp, err)
}

// GetAccount — GET /v1/accounts/{id}
func (h *Account) GetAccount(w http.ResponseWriter, r *http.Request) {
	customerID, ok := customerIDFromClaims(w, r)
	if !ok {
		return
	}

	accID := r.PathValue("id")
	if _, err := uuid.Parse(accID); err != nil {
		apierr.WriteStatus(w, r, codes.InvalidArgument, "invalid account id")
		return
	}

	// IDOR-защита: клиент может смотреть только свои счета
	isOwner, err := checkAccountOwnership(r.Context(), h.client, customerID, accID)
	if err != nil {
		respondProtoJSON(w, r, nil, err)
		return
	}
	if !isOwner {
		apierr.WriteStatus(w, r, codes.PermissionDenied, "this is not your account")
		return
	}

	resp, err := h.client.GetAccount(r.Context(), &accountv1.GetAccountRequest{
		AccountId: accID,
	})
	respondProtoJSON(w, r, resp, err)
}

func (h *Account) GetBalance(w http.ResponseWriter, r *http.Request) {
	customerID, ok := customerIDFromClaims(w, r)
	if !ok {
		return
	}

	accID := r.PathValue("id")
	if _, err := uuid.Parse(accID); err != nil {
		apierr.WriteStatus(w, r, codes.InvalidArgument, "invalid account id")
		return
	}
	isOwner, err := checkAccountOwnership(r.Context(), h.client, customerID, accID)
	if err != nil {
		respondProtoJSON(w, r, nil, err)
		return
	}
	if !isOwner {
		apierr.WriteStatus(w, r, codes.PermissionDenied, "this is not your account")
		return
	}
	resp, err := h.ledgerClient.GetBalance(r.Context(), &ledgerv1.GetBalanceRequest{
		AccountId: accID,
	})

	respondProtoJSON(w, r, resp, err)
}

func (h *Account) CloseAccount(w http.ResponseWriter, r *http.Request) {
	customerID, ok := customerIDFromClaims(w, r)
	if !ok {
		return
	}

	accID := r.PathValue("id")
	if _, err := uuid.Parse(accID); err != nil {
		apierr.WriteStatus(w, r, codes.InvalidArgument, "invalid account id")
		return
	}

	// Проверяем IDOR (что счет принадлежит клиенту)
	isOwner, err := checkAccountOwnership(r.Context(), h.client, customerID, accID)
	if err != nil {
		respondProtoJSON(w, r, nil, err)
		return
	}
	if !isOwner {
		apierr.WriteStatus(w, r, codes.PermissionDenied, "you do not own this account")
		return
	}

	resp, err := h.client.CloseAccount(r.Context(), &accountv1.CloseAccountRequest{
		AccountId: accID,
	})
	respondProtoJSON(w, r, resp, err)
}

// BlockAccount — POST /v1/accounts/{id}/block (только OFFICER/ADMIN)
func (h *Account) BlockAccount(w http.ResponseWriter, r *http.Request) {
	claims, ok := reqctx.Claims(r.Context())
	if !ok {
		apierr.WriteStatus(w, r, codes.Unauthenticated, "authentication required")
		return
	}

	// Проверка роли
	if claims.Role != roles.RoleOfficer && claims.Role != roles.RoleAdmin {
		apierr.WriteStatus(w, r, codes.PermissionDenied, "only officers can block accounts")
		return
	}

	accID := r.PathValue("id")
	if _, err := uuid.Parse(accID); err != nil {
		apierr.WriteStatus(w, r, codes.InvalidArgument, "invalid account id")
		return
	}

	var req accountv1.BlockAccountRequest
	if !parseProtoJSON(w, r, &req) {
		return
	}
	req.AccountId = accID // Берем ID из URL

	resp, err := h.client.BlockAccount(r.Context(), &req)
	respondProtoJSON(w, r, resp, err)
}