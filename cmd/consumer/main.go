package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"

	chdriver "github.com/ClickHouse/clickhouse-go/v2"
	natsgo "github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	chrepo "github.com/vuifhaolain/onboarding/internal/clickhouse"
	"github.com/vuifhaolain/onboarding/internal/consumer"
	natspub "github.com/vuifhaolain/onboarding/internal/nats"
	"github.com/vuifhaolain/onboarding/internal/pet"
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

	repo := chrepo.NewRepository(conn)

	// Create one durable consumer per species
	var wg sync.WaitGroup
	for _, species := range pet.AllSpecies() {
		durableName := "pet-" + species
		filterSubject := "pets." + species

		jsCons, err := js.CreateOrUpdateConsumer(ctx, "PETS", jetstream.ConsumerConfig{
			Durable:       durableName,
			AckPolicy:     jetstream.AckExplicitPolicy,
			FilterSubject: filterSubject,
		})
		if err != nil {
			logger.Error("create consumer", "species", species, "error", err)
			os.Exit(1)
		}

		cons := consumer.NewConsumer(repo, logger)
		logger.Info("consumer starting", "species", species, "durable", durableName, "subject", filterSubject)

		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := cons.Run(ctx, jsCons); err != nil {
				logger.Error("consumer run", "species", species, "error", err)
			}
		}()
	}

	wg.Wait()
	logger.Info("all consumers stopped")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
