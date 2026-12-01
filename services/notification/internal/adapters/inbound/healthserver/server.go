package healthserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/Mazik-kun/mini-core/services/notification/internal/core/app"
)

type Server struct {
	pool *pgxpool.Pool
	list *app.ListUseCase
}

func New(pool *pgxpool.Pool, list *app.ListUseCase) *Server {
	return &Server{pool: pool, list: list}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.healthz)
	mux.HandleFunc("/readyz", s.readyz)
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/debug/notifications", s.listNotifications)
	return mux
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	if err := s.pool.Ping(r.Context()); err != nil {
		http.Error(w, `{"status":"db-unavailable"}`, http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ready"}`))
}

func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	items, err := s.list.List(r.Context(), q.Get("event_type"), q.Get("status"), int32(limit), int32(offset))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type item struct {
		ID        string  `json:"id"`
		EventID   string  `json:"event_id"`
		EventType string  `json:"event_type"`
		Recipient string  `json:"recipient_user_id"`
		Status    string  `json:"status"`
		Attempts  int     `json:"attempts"`
		LastError string  `json:"last_error,omitempty"`
		CreatedAt string  `json:"created_at"`
		SentAt    *string `json:"sent_at,omitempty"`
	}
	resp := make([]item, 0, len(items))
	for _, n := range items {
		var sentAt *string
		if n.SentAt != nil {
			s := n.SentAt.Format("2006-01-02T15:04:05Z07:00")
			sentAt = &s
		}
		resp = append(resp, item{
			ID: n.ID.String(), EventID: n.EventID, EventType: n.EventType,
			Recipient: n.RecipientUserID.String(), Status: n.Status,
			Attempts: n.Attempts, LastError: n.LastError,
			CreatedAt: n.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			SentAt:    sentAt,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"items": resp})
}