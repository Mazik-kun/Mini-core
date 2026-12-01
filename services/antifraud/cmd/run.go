package main

import (
    "context"
    "fmt"
    "log/slog"
    "net"
    "time"
    "github.com/Mazik-kun/mini-core/pkg/authjwt"    
    "github.com/Mazik-kun/mini-core/pkg/grpc/interceptors"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/redis/go-redis/v9"
    "golang.org/x/sync/errgroup"
    "google.golang.org/grpc"
    "google.golang.org/grpc/health"
    healthpb "google.golang.org/grpc/health/grpc_health_v1"

    afv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/antifraud/v1"
    kafkautil "github.com/Mazik-kun/mini-core/pkg/kafka"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/adapters/inbound/grpcserver"
    kafkaconsumer "github.com/Mazik-kun/mini-core/services/antifraud/internal/adapters/outbound/kafka"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/adapters/outbound/postgres"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/adapters/outbound/postgres/db"
    redisadapter "github.com/Mazik-kun/mini-core/services/antifraud/internal/adapters/outbound/redis"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/config"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/core/app"
)

func run(ctx context.Context, cfg *config.Config, log *slog.Logger) error {
    pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
    if err != nil { return fmt.Errorf("db: %w", err) }
    defer pool.Close()

    q := db.New(pool)
    ruleRepo := postgres.NewRuleRepo(q)
    checkRepo := postgres.NewCheckRepo(q)
    aggRepo := postgres.NewAggregatesRepo(q)

    rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
    defer rdb.Close()
    velocity := redisadapter.NewVelocity(rdb)

    checkUC := app.NewCheckTransferUseCase(ruleRepo, checkRepo, velocity, aggRepo, log)
    listUC := app.NewListRulesUseCase(ruleRepo)
    updateUC := app.NewUpdateRuleUseCase(ruleRepo)

    publicKey, err := authjwt.LoadPublicKeyFromFile(cfg.JWTPublicKeyPath)
    if err != nil {
        return fmt.Errorf("load jwt public key: %w", err)
    }
    authVerifier := authjwt.NewVerifier(publicKey)
    grpcServer := grpc.NewServer(
    grpc.ChainUnaryInterceptor(
        interceptors.Recovery(log),
        interceptors.Logging(log),
        interceptors.RequestID(),
        interceptors.UnaryAuthInterceptor(authVerifier, map[string]bool{
            "/bank.antifraud.v1.AntifraudService/CheckTransfer": true,
        }),
    ),
)
    afv1.RegisterAntifraudServiceServer(grpcServer, grpcserver.NewServer(checkUC, listUC, updateUC, log))

    healthSrv := health.NewServer()
    healthpb.RegisterHealthServer(grpcServer, healthSrv)
    healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

    dedupe := kafkautil.NewRedisDedupeStore(rdb) // если такой есть в pkg/kafka/dedupe.go
    consumer := kafkaconsumer.NewConsumer(cfg.KafkaBrokers, cfg.KafkaTopic, cfg.KafkaGroupID, dedupe, aggRepo, log)

    g, gctx := errgroup.WithContext(ctx)

    g.Go(func() error {
        log.Info("antifraud kafka consumer started")
        return consumer.Run(gctx)
    })
    g.Go(func() error {
        lis, err := net.Listen("tcp", cfg.GRPCAddr)
        if err != nil { return fmt.Errorf("listen: %w", err) }
        log.Info("antifraud gRPC started", "addr", cfg.GRPCAddr)
        go func() {
            <-gctx.Done()
            healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
            done := make(chan struct{})
            go func() { grpcServer.GracefulStop(); close(done) }()
            select { case <-done: case <-time.After(5 * time.Second): grpcServer.Stop() }
        }()
        return grpcServer.Serve(lis)
    })
    return g.Wait()
}