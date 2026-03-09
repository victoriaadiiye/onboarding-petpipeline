package loadgen

import (
	"context"
	"math/rand/v2"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// Config holds the load test configuration.
type Config struct {
	Count   int     // 0 = infinite
	Rate    float64 // requests per second per worker
	Workers int
}

// Run executes the load test with the given config and sender.
func Run(ctx context.Context, cfg Config, sender Sender) (Summary, error) {
	if cfg.Workers <= 0 {
		cfg.Workers = 1
	}

	results := make(chan Result, cfg.Workers*100)
	var wg sync.WaitGroup

	start := time.Now()

	for i := range cfg.Workers {
		wg.Add(1)
		count := workerCount(cfg.Count, cfg.Workers, i)
		go func() {
			defer wg.Done()
			worker(ctx, count, cfg.Rate, sender, results)
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var all []Result
	for r := range results {
		all = append(all, r)
	}

	s := Compute(all)
	s.Elapsed = time.Since(start)
	return s, nil
}

// workerCount returns how many requests worker i should send.
// Distributes count evenly; remainder goes to the first workers.
func workerCount(total, workers, i int) int {
	if total == 0 {
		return 0 // infinite
	}
	base := total / workers
	if i < total%workers {
		return base + 1
	}
	return base
}

func worker(ctx context.Context, count int, rps float64, sender Sender, results chan<- Result) {
	limiter := rate.NewLimiter(rate.Limit(rps), 1)
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))

	sent := 0
	for {
		if count > 0 && sent >= count {
			return
		}
		if err := limiter.Wait(ctx); err != nil {
			return // context cancelled
		}
		p := Generate(rng)
		results <- sender.Send(ctx, p)
		sent++
	}
}
