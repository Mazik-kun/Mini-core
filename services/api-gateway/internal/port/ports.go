// Package port — интерфейсы, которые потребляют middleware и хендлеры.
package port

import (
	"context"
	"crypto/ed25519"
	"errors"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	afv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/antifraud/v1"
	accountv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/account/v1"
	authv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/auth/v1"
	customerv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/customer/v1"
	documentv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/document/v1"
	kycv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/kyc/v1"
	ledgerv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/ledger/v1"
)

var (
	// ErrKeyNotFound — kid неизвестен даже после on-demand refresh.
	ErrKeyNotFound = errors.New("jwks: key not found")
	// ErrJWKSUnavailable — не удалось получить JWKS у auth-service.
	ErrJWKSUnavailable = errors.New("jwks: unavailable")
)

type JWKSProvider interface {
	KeyByID(ctx context.Context, kid string) (ed25519.PublicKey, error)
}

type RateLimiter interface {
	Allow(ctx context.Context, key string) (allowed bool, retryAfter time.Duration, err error)
}

// AuthClient — интерфейс для хендлеров auth.
type AuthClient interface {
	Register(ctx context.Context, in *authv1.RegisterRequest, opts ...grpc.CallOption) (*authv1.RegisterResponse, error)
	Login(ctx context.Context, in *authv1.LoginRequest, opts ...grpc.CallOption) (*authv1.LoginResponse, error)
	Refresh(ctx context.Context, in *authv1.RefreshRequest, opts ...grpc.CallOption) (*authv1.LoginResponse, error)
	Logout(ctx context.Context, in *authv1.LogoutRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)
	CreateOfficer(ctx context.Context, in *authv1.CreateOfficerRequest, opts ...grpc.CallOption) (*authv1.RegisterResponse, error)
}

// CustomerClient — часть customerv1.CustomerServiceClient, нужная ручным хендлерам.
type CustomerClient interface {
	GetCustomer(ctx context.Context, in *customerv1.GetCustomerRequest, opts ...grpc.CallOption) (*customerv1.Customer, error)
	UpdateProfile(ctx context.Context, in *customerv1.UpdateProfileRequest, opts ...grpc.CallOption) (*customerv1.Customer, error)
	GetCustomerStatus(ctx context.Context, in *customerv1.GetCustomerStatusRequest, opts ...grpc.CallOption) (*customerv1.GetCustomerStatusResponse, error)
	ListCustomers(ctx context.Context, in *customerv1.ListCustomersRequest, opts ...grpc.CallOption) (*customerv1.ListCustomersResponse, error)
}

// DocumentClient — часть documentv1.DocumentServiceClient, нужная ручным хендлерам.
type DocumentClient interface {
	InitUpload(ctx context.Context, in *documentv1.InitUploadRequest, opts ...grpc.CallOption) (*documentv1.InitUploadResponse, error)
	ConfirmUpload(ctx context.Context, in *documentv1.ConfirmUploadRequest, opts ...grpc.CallOption) (*documentv1.Document, error)
	GetDownloadUrl(ctx context.Context, in *documentv1.GetDownloadUrlRequest, opts ...grpc.CallOption) (*documentv1.GetDownloadUrlResponse, error)
}

// KYCClient — часть kycv1.KycServiceClient, нужная ручным хендлерам.
type KYCClient interface {
	SubmitApplication(ctx context.Context, in *kycv1.SubmitApplicationRequest, opts ...grpc.CallOption) (*kycv1.Application, error)
	ClaimApplication(ctx context.Context, in *kycv1.ClaimApplicationRequest, opts ...grpc.CallOption) (*kycv1.Application, error)
	ApproveApplication(ctx context.Context, in *kycv1.ApproveApplicationRequest, opts ...grpc.CallOption) (*kycv1.Application, error)
	GetApplication(ctx context.Context, in *kycv1.GetApplicationRequest, opts ...grpc.CallOption) (*kycv1.Application, error)
	ListApplications(ctx context.Context, in *kycv1.ListApplicationsRequest, opts ...grpc.CallOption) (*kycv1.ListApplicationsResponse, error)
	RejectApplication(ctx context.Context, in *kycv1.RejectApplicationRequest, opts ...grpc.CallOption) (*kycv1.Application, error)
	RequestMoreDocuments(ctx context.Context, in *kycv1.RequestMoreDocumentsRequest, opts ...grpc.CallOption) (*kycv1.Application, error)
	ResubmitApplication(ctx context.Context, in *kycv1.ResubmitApplicationRequest, opts ...grpc.CallOption) (*kycv1.Application, error)
}

type AccountClient interface {
	GetAccount(ctx context.Context, in *accountv1.GetAccountRequest, opts ...grpc.CallOption) (*accountv1.Account, error)
	ListAccounts(ctx context.Context, in *accountv1.ListAccountsRequest, opts ...grpc.CallOption) (*accountv1.ListAccountsResponse, error)
	GetBalance(ctx context.Context, in *accountv1.GetBalanceRequest, opts ...grpc.CallOption) (*accountv1.GetBalanceResponse, error)
	OpenAccount(ctx context.Context, in *accountv1.OpenAccountRequest, opts ...grpc.CallOption) (*accountv1.Account, error)
	CloseAccount(ctx context.Context, in *accountv1.CloseAccountRequest, opts ...grpc.CallOption) (*accountv1.Account, error)
    BlockAccount(ctx context.Context, req *accountv1.BlockAccountRequest, opts ...grpc.CallOption) (*accountv1.Account, error)
}

type LedgerClient interface {
	Transfer(ctx context.Context, in *ledgerv1.TransferRequest, opts ...grpc.CallOption) (*ledgerv1.Transaction, error)
	GetBalance(ctx context.Context, in *ledgerv1.GetBalanceRequest, opts ...grpc.CallOption) (*ledgerv1.GetBalanceResponse, error)
	Deposit(ctx context.Context, in *ledgerv1.DepositRequest, opts ...grpc.CallOption) (*ledgerv1.Transaction, error)
	GetTransaction(ctx context.Context, in *ledgerv1.GetTransactionRequest, opts ...grpc.CallOption) (*ledgerv1.Transaction, error)
	ListTransactions(ctx context.Context, in *ledgerv1.ListTransactionsRequest, opts ...grpc.CallOption) (*ledgerv1.ListTransactionsResponse, error)
}

type AntifraudClient interface {
	ListRules(ctx context.Context, req *afv1.ListRulesRequest, opts ...grpc.CallOption) (*afv1.ListRulesResponse, error)
	UpdateRule(ctx context.Context, req *afv1.UpdateRuleRequest, opts ...grpc.CallOption) (*afv1.Rule, error)
}