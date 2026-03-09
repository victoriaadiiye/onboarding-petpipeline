package loadgen

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/vuifhaolain/onboarding/internal/pet"
)

// Sender abstracts the HTTP call for testing.
type Sender interface {
	Send(ctx context.Context, p pet.Pet) Result
}

// HTTPSender sends pet records to the ingestion endpoint.
type HTTPSender struct {
	url    string
	client *http.Client
}

// NewHTTPSender creates a sender targeting the given URL.
func NewHTTPSender(url string, client *http.Client) *HTTPSender {
	return &HTTPSender{url: url, client: client}
}

// Send posts a pet record and returns the result.
func (s *HTTPSender) Send(ctx context.Context, p pet.Pet) Result {
	data, err := json.Marshal(p)
	if err != nil {
		return Result{Err: fmt.Errorf("marshal: %w", err)}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(data))
	if err != nil {
		return Result{Err: fmt.Errorf("new request: %w", err)}
	}
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := s.client.Do(req)
	latency := time.Since(start)

	if err != nil {
		return Result{Err: err, Latency: latency}
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	return Result{StatusCode: resp.StatusCode, Latency: latency}
}

// DryRunSender prints pet JSON without making HTTP requests.
type DryRunSender struct {
	w io.Writer
}

// NewDryRunSender creates a sender that writes JSON to w.
func NewDryRunSender(w io.Writer) *DryRunSender {
	return &DryRunSender{w: w}
}

// Send prints the pet as JSON and returns a success result.
func (s *DryRunSender) Send(_ context.Context, p pet.Pet) Result {
	data, err := json.Marshal(p)
	if err != nil {
		return Result{Err: fmt.Errorf("marshal: %w", err)}
	}
	fmt.Fprintf(s.w, "%s\n", data)
	return Result{StatusCode: 200}
}
