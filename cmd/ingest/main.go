package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	chdriver "github.com/ClickHouse/clickhouse-go/v2"
	natsgo "github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	chrepo "github.com/vuifhaolain/onboarding/internal/clickhouse"
	"github.com/vuifhaolain/onboarding/internal/ingest"
	natspub "github.com/vuifhaolain/onboarding/internal/nats"
	"github.com/vuifhaolain/onboarding/internal/query"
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

	// Handlers
	pub := natspub.NewPublisher(js)
	ingestHandler := ingest.NewHandler(pub)

	repo := chrepo.NewRepository(conn)
	queryHandler := query.NewHandler(repo)

	// Routes
	mux := http.NewServeMux()
	mux.Handle("POST /ingest", ingestHandler)
	mux.HandleFunc("GET /pets", queryHandler.HandleList)
	mux.HandleFunc("GET /pets/{id}", queryHandler.HandleGetByID)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		logger.Info("ingestion service starting", "addr", ":8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	srv.Shutdown(shutdownCtx)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
