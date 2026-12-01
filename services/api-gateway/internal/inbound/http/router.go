package httpserver

import (
	"log/slog"
	"net/http"

	"github.com/Mazik-kun/mini-core/services/api-gateway/internal/config"
	"github.com/Mazik-kun/mini-core/services/api-gateway/internal/inbound/http/handlers"
	"github.com/Mazik-kun/mini-core/services/api-gateway/internal/inbound/http/middleware"
	"github.com/Mazik-kun/mini-core/services/api-gateway/internal/observability"
	"github.com/Mazik-kun/mini-core/services/api-gateway/internal/port"
)

type Deps struct {
	Log     *slog.Logger
	Metrics *observability.Metrics

	Gateway http.Handler // grpc-gateway (сгенерированные хендлеры)
	Me      *handlers.Me
	Health  *handlers.Health
	Auth     *handlers.Auth
	Customer *handlers.Customer
	Antifraud *handlers.Antifraud

	JWKS        port.JWKSProvider
	UserLimiter port.RateLimiter
	IPLimiter   port.RateLimiter

	JWTIssuer   string
	CORSOrigins []string
	TrustXFF    bool

	Document *handlers.Document
	KYC      *handlers.KYC

	Account *handlers.Account

	Ledger *handlers.Ledger
}


func NewRouter(d Deps) http.Handler {
	inner := http.NewServeMux()
	
	inner.HandleFunc("GET /v1/customers/me", d.Me.GetMe)
	inner.HandleFunc("PATCH /v1/customers/me", d.Me.UpdateMe)
	inner.HandleFunc("GET /v1/customers/me/status", d.Me.GetStatus)
	
	inner.HandleFunc("POST /v1/auth/register", d.Auth.Register)
	inner.HandleFunc("POST /v1/auth/login", d.Auth.Login)
	inner.HandleFunc("POST /v1/auth/refresh", d.Auth.Refresh)
	inner.HandleFunc("POST /v1/auth/logout", d.Auth.Logout)
	inner.HandleFunc("POST /v1/auth/officers", d.Auth.CreateOfficer)
	
	inner.HandleFunc("GET /v1/customers", d.Customer.List)
	inner.HandleFunc("GET /v1/customers/{customer_id}", d.Customer.GetByID) 

	inner.HandleFunc("POST /v1/documents/init-upload", d.Document.InitUpload)
	inner.HandleFunc("POST /v1/documents/confirm-upload", d.Document.ConfirmUpload)
	inner.HandleFunc("GET /v1/documents/{id}/url", d.Document.GetDownloadURL)

	inner.HandleFunc("POST /v1/kyc/applications", d.KYC.Submit)
	inner.HandleFunc("POST /v1/kyc/applications/{id}/claim", d.KYC.Claim)
	inner.HandleFunc("POST /v1/kyc/applications/{id}/approve", d.KYC.Approve)
	inner.HandleFunc("GET /v1/kyc/applications", d.KYC.List)                      
	inner.HandleFunc("GET /v1/kyc/applications/{id}", d.KYC.Get)                   
	inner.HandleFunc("POST /v1/kyc/applications/{id}/reject", d.KYC.Reject)        
	inner.HandleFunc("POST /v1/kyc/applications/{id}/request-docs", d.KYC.RequestDocs) 
	inner.HandleFunc("POST /v1/kyc/applications/{id}/resubmit", d.KYC.Resubmit)    

	inner.HandleFunc("GET /v1/accounts", d.Account.ListMyAccounts)
	inner.HandleFunc("GET /v1/accounts/{id}", d.Account.GetAccount)
	inner.HandleFunc("GET /v1/accounts/{id}/balance", d.Account.GetBalance)
	inner.HandleFunc("POST /v1/accounts", d.Account.OpenAccount)
	inner.HandleFunc("POST /v1/accounts/{id}/close", d.Account.CloseAccount)
	inner.HandleFunc("POST /v1/accounts/{id}/block", d.Account.BlockAccount)

	inner.HandleFunc("GET /v1/accounts/{id}/transactions", d.Ledger.ListByAccount)
	inner.HandleFunc("GET /v1/transactions/{id}", d.Ledger.GetTransaction)
	inner.HandleFunc("POST /v1/transfers", d.Ledger.Transfer)
	inner.HandleFunc("POST /v1/ledger/deposit", d.Ledger.Deposit)

	inner.HandleFunc("GET /v1/antifraud/rules", d.Antifraud.ListRules)
	inner.HandleFunc("PATCH /v1/antifraud/rules/{rule_id}", d.Antifraud.UpdateRule)

	chain := middleware.Chain(
		middleware.Recovery(d.Log),
		middleware.RequestID(),
		middleware.Tracing(),
		middleware.Logging(d.Log, d.TrustXFF),
		middleware.Metrics(d.Metrics),
		middleware.CORS(d.CORSOrigins),
		middleware.BodyLimit(config.MaxBodyBytes),
		middleware.Auth(d.JWKS, d.JWTIssuer, d.Log),
		middleware.RateLimit(d.UserLimiter, d.IPLimiter, d.TrustXFF, d.Metrics, d.Log),
	)

	root := http.NewServeMux()
	root.HandleFunc("GET /healthz", d.Health.Live)
	root.HandleFunc("GET /readyz", d.Health.Ready)
	root.Handle("/", chain(inner))
	return root
}