package main

import (
    "context"
    "log/slog"
    "os"
    "os/signal"
    "syscall"

    "github.com/Mazik-kun/mini-core/services/antifraud/internal/config"
)

func main() {
    log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
    cfg, err := config.Load()
    if err != nil { log.Error("config", "err", err); os.Exit(1) }

    ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer cancel()
    if err := run(ctx, cfg, log); err != nil {
        log.Error("run", "err", err); os.Exit(1)
    }
}