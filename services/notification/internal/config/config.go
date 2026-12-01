package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	envloader "github.com/Mazik-kun/mini-core/pkg/config"
)

type Config struct {
	HTTPAddr    string
	DatabaseURL string
	RedisAddr   string
	LogLevel    string

	KafkaBrokers []string
	KafkaTopics  []string
	KafkaGroupID string
	DLQTopic     string
	MaxAttempts  int
}

func Load() (*Config, error) {
	envloader.LoadEnv()

	cfg := &Config{
		HTTPAddr:     getEnv("NOTIFICATION_HTTP_ADDR", ":50059"),
		DatabaseURL:  os.Getenv("NOTIFICATION_DATABASE_URL"),
		RedisAddr:    getEnv("NOTIFICATION_REDIS_ADDR", "redis:6379"),
		LogLevel:     getEnv("NOTIFICATION_LOG_LEVEL", "info"),
		KafkaBrokers: splitCSV(getEnv("NOTIFICATION_KAFKA_BROKERS", "kafka:19092")),
		KafkaTopics:  splitCSV(getEnv("NOTIFICATION_KAFKA_TOPICS", "kyc.events,ledger.events,auth.events")),
		KafkaGroupID: getEnv("NOTIFICATION_KAFKA_GROUP_ID", "notification-service"),
		DLQTopic:     getEnv("NOTIFICATION_DLQ_TOPIC", "notification.dlq"),
		MaxAttempts:  atoi(getEnv("NOTIFICATION_MAX_ATTEMPTS", "5"), 5),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("invalid notification config: %w", errors.New("NOTIFICATION_DATABASE_URL is required"))
	}
	return cfg, nil
}

func getEnv(name, def string) string {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		return v
	}
	return def
}

func splitCSV(raw string) []string {
	var out []string
	for _, p := range strings.Split(raw, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func atoi(s string, def int) int {
	var n int
	if _, err := fmt.Sscanf(s, "%d", &n); err != nil {
		return def
	}
	return n
}