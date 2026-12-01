package config

import (
    "errors"
    "fmt"
    "os"
    "strings"
    envloader "github.com/Mazik-kun/mini-core/pkg/config"
)

type Config struct {
    GRPCAddr     string
    DatabaseURL  string
    LogLevel     string

    RedisAddr    string

    KafkaBrokers []string
    KafkaTopic   string
    KafkaGroupID string
    JWTPublicKeyPath string
}

func Load() (*Config, error) {
    envloader.LoadEnv()
    cfg := &Config{
        GRPCAddr:     getEnv("ANTIFRAUD_GRPC_ADDR", ":50058"),
        DatabaseURL:  os.Getenv("ANTIFRAUD_DATABASE_URL"),
        LogLevel:     getEnv("ANTIFRAUD_LOG_LEVEL", "info"),
        RedisAddr:    getEnv("ANTIFRAUD_REDIS_ADDR", "redis:6379"),
        KafkaBrokers: splitCSV(getEnv("ANTIFRAUD_KAFKA_BROKERS", "kafka:19092")),
        KafkaTopic:   getEnv("ANTIFRAUD_KAFKA_TOPIC", "ledger.events"),
        KafkaGroupID: getEnv("ANTIFRAUD_KAFKA_GROUP_ID", "antifraud-service"),
        JWTPublicKeyPath: getEnv("JWT_PUBLIC_KEY_PATH", "./secrets/jwt_public.pem"),
    }
    if cfg.DatabaseURL == "" {
        return nil, fmt.Errorf("invalid antifraud config: %w",
            errors.New("ANTIFRAUD_DATABASE_URL is required"))
    }
    return cfg, nil
}
func getEnv(n, d string) string {
    if v := strings.TrimSpace(os.Getenv(n)); v != "" { return v }
    return d
}
func splitCSV(raw string) []string {
    var out []string
    for _, p := range strings.Split(raw, ",") {
        if p = strings.TrimSpace(p); p != "" { out = append(out, p) }
    }
    return out
}