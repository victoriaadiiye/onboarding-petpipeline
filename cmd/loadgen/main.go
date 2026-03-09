package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/vuifhaolain/onboarding/internal/loadgen"
)

func main() {
	var (
		count   = flag.Int("count", 0, "number of records to send (0 = infinite)")
		rps     = flag.Float64("rate", 10, "requests per second per worker")
		workers = flag.Int("workers", 1, "number of concurrent workers")
		url     = flag.String("url", "http://localhost:8180/ingest", "target ingestion endpoint")
		dryRun  = flag.Bool("dry-run", false, "print generated payloads without sending")
	)

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: loadgen [flags]\n\nGenerates randomised pet records and sends them to the ingestion endpoint.\n\nFlags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *rps <= 0 {
		fmt.Fprintln(os.Stderr, "error: --rate must be positive")
		os.Exit(1)
	}
	if *workers <= 0 {
		fmt.Fprintln(os.Stderr, "error: --workers must be positive")
		os.Exit(1)
	}

	var sender loadgen.Sender
	if *dryRun {
		sender = loadgen.NewDryRunSender(os.Stdout)
	} else {
		sender = loadgen.NewHTTPSender(*url, &http.Client{Timeout: 10 * time.Second})
	}

	cfg := loadgen.Config{
		Count:   *count,
		Rate:    *rps,
		Workers: *workers,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if *count == 0 {
		fmt.Fprintf(os.Stderr, "Sending infinite requests at %.0f rps/worker with %d worker(s) to %s (Ctrl+C to stop)\n", *rps, *workers, *url)
	} else {
		fmt.Fprintf(os.Stderr, "Sending %d requests at %.0f rps/worker with %d worker(s) to %s\n", *count, *rps, *workers, *url)
	}

	summary, err := loadgen.Run(ctx, cfg, sender)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprint(os.Stderr, summary.String())
}
