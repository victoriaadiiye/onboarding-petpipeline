package loadgen

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/vuifhaolain/onboarding/internal/pet"
)

type mockSender struct {
	mu    sync.Mutex
	calls int
}

func (m *mockSender) Send(_ context.Context, _ pet.Pet) Result {
	m.mu.Lock()
	m.calls++
	m.mu.Unlock()
	return Result{StatusCode: 201, Latency: 1 * time.Millisecond}
}

func TestRunCount(t *testing.T) {
	sender := &mockSender{}
	cfg := Config{
		Count:   20,
		Rate:    1000, // high rate so test is fast
		Workers: 1,
	}

	summary, err := Run(context.Background(), cfg, sender)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	if summary.Total != 20 {
		t.Fatalf("total = %d, want 20", summary.Total)
	}
	if summary.Success != 20 {
		t.Fatalf("success = %d, want 20", summary.Success)
	}

	sender.mu.Lock()
	calls := sender.calls
	sender.mu.Unlock()
	if calls != 20 {
		t.Fatalf("sender called %d times, want 20", calls)
	}
}

func TestRunMultipleWorkers(t *testing.T) {
	sender := &mockSender{}
	cfg := Config{
		Count:   100,
		Rate:    10000,
		Workers: 4,
	}

	summary, err := Run(context.Background(), cfg, sender)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	if summary.Total != 100 {
		t.Fatalf("total = %d, want 100", summary.Total)
	}

	sender.mu.Lock()
	calls := sender.calls
	sender.mu.Unlock()
	if calls != 100 {
		t.Fatalf("sender called %d times, want 100", calls)
	}
}

func TestRunContextCancellation(t *testing.T) {
	sender := &mockSender{}
	cfg := Config{
		Count:   0, // infinite
		Rate:    1000,
		Workers: 1,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	summary, err := Run(ctx, cfg, sender)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	if summary.Total == 0 {
		t.Fatal("expected some requests to be sent before cancellation")
	}

	sender.mu.Lock()
	calls := sender.calls
	sender.mu.Unlock()
	if calls != summary.Total {
		t.Fatalf("sender calls %d != summary total %d", calls, summary.Total)
	}
}
