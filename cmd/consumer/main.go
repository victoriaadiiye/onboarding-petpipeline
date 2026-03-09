package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	chdriver "github.com/ClickHouse/clickhouse-go/v2"
	natsgo "github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	chrepo "github.com/vuifhaolain/onboarding/internal/clickhouse"
	"github.com/vuifhaolain/onboarding/internal/consumer"
	natspub "github.com/vuifhaolain/onboarding/internal/nats"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	natsURL := envOr("NATS_URL", "nats://localhost:4222")
	chAddr := envOr("CLICKHOUSE_ADDR", "localhost:9000")

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Connect NATS
	nc, err := natsgo.Connect(natsURL)
	if err != nil {
		logger.Error("connect to NATS", "error", err)
		os.Exit(1)
	}
	defer nc.Close()

	js, err := jetstream.New(nc)
	if err != nil {
		logger.Error("create JetStream", "error", err)
		os.Exit(1)
	}

	if err := natspub.EnsureStream(ctx, js); err != nil {
		logger.Error("ensure stream", "error", err)
		os.Exit(1)
	}

	// Connect ClickHouse
	conn, err := chdriver.Open(&chdriver.Options{
		Addr: []string{chAddr},
	})
	if err != nil {
		logger.Error("connect to ClickHouse", "error", err)
		os.Exit(1)
	}
	defer conn.Close()

	// Create consumer
	repo := chrepo.NewRepository(conn)
	cons := consumer.NewConsumer(repo, logger)

	// Subscribe with durable consumer
	jsCons, err := js.CreateOrUpdateConsumer(ctx, "PETS", jetstream.ConsumerConfig{
		Durable:   "pet-persister",
		AckPolicy: jetstream.AckExplicitPolicy,
	})
	if err != nil {
		logger.Error("create consumer", "error", err)
		os.Exit(1)
	}

	logger.Info("consumer starting", "stream", "PETS", "consumer", "pet-persister")

	if err := cons.Run(ctx, jsCons); err != nil {
		logger.Error("consumer run", "error", err)
		os.Exit(1)
	}

	logger.Info("consumer stopped")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
