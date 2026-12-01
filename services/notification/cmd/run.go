package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/errgroup"

	kafkautil "github.com/Mazik-kun/mini-core/pkg/kafka"
	"github.com/Mazik-kun/mini-core/services/notification/internal/adapters/inbound/healthserver"
	notifkafka "github.com/Mazik-kun/mini-core/services/notification/internal/adapters/outbound/kafka"
	"github.com/Mazik-kun/mini-core/services/notification/internal/adapters/outbound/postgres"
	"github.com/Mazik-kun/mini-core/services/notification/internal/adapters/outbound/postgres/db"
	"github.com/Mazik-kun/mini-core/services/notification/internal/config"
	"github.com/Mazik-kun/mini-core/services/notification/internal/core/app"
	"github.com/Mazik-kun/mini-core/services/notification/internal/core/domain"
)

func run(ctx context.Context, cfg *config.Config, log *slog.Logger) error {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("db connect: %w", err)
	}
	defer pool.Close()

	repo := postgres.NewRepo(db.New(pool))
	handleUC := app.NewHandleEventUseCase(repo, log)
	listUC := app.NewListUseCase(repo)

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()

	producer := kafkautil.NewProducer(cfg.KafkaBrokers)
	defer producer.Close()
	dlq := notifkafka.NewDLQ(producer, cfg.DLQTopic)

	// ⚠️ FailEvery=1 для acceptance-теста DLQ; для прода/демо — 0.
	sender := app.NewMockSender(0)
	retry := app.NewRetryWorker(repo, dlq, sender, domain.DefaultRetryPolicy(), log)

	health := healthserver.New(pool, listUC)
	httpSrv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           health.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	g, gctx := errgroup.WithContext(ctx)

	for _, topic := range cfg.KafkaTopics {
		topic := topic
		g.Go(func() error {
			c := notifkafka.NewConsumer(cfg.KafkaBrokers, topic, cfg.KafkaGroupID, handleUC, log)
			log.Info("notification consumer started", "topic", topic, "group", cfg.KafkaGroupID)
			return c.Run(gctx)
		})
	}

	g.Go(func() error {
		log.Info("notification retry worker started")
		return retry.Run(gctx)
	})

	g.Go(func() error {
		log.Info("notification health server started", "addr", cfg.HTTPAddr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})

	g.Go(func() error {
		<-gctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		log.Info("shutting down notification http...")
		return httpSrv.Shutdown(shutdownCtx)
	})

	return g.Wait()
}