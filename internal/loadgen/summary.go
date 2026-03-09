package loadgen

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Result captures a single request outcome.
type Result struct {
	StatusCode int
	Latency    time.Duration
	Err        error
}

// Summary holds aggregate statistics from a load test run.
type Summary struct {
	Total    int
	Success  int
	Failures int
	Elapsed  time.Duration
	P50      time.Duration
	P95      time.Duration
	P99      time.Duration
}

// Compute builds a Summary from a slice of Results.
func Compute(results []Result) Summary {
	if len(results) == 0 {
		return Summary{}
	}

	var s Summary
	s.Total = len(results)

	latencies := make([]time.Duration, 0, len(results))
	for _, r := range results {
		latencies = append(latencies, r.Latency)
		if r.Err == nil && r.StatusCode >= 200 && r.StatusCode < 300 {
			s.Success++
		} else {
			s.Failures++
		}
	}

	slices.Sort(latencies)
	s.P50 = percentile(latencies, 0.50)
	s.P95 = percentile(latencies, 0.95)
	s.P99 = percentile(latencies, 0.99)

	return s
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p)
	return sorted[idx]
}

// String formats the summary for terminal output.
func (s Summary) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "--- Load Test Summary ---\n")
	fmt.Fprintf(&b, "Total: %d | Success: %d | Failures: %d\n", s.Total, s.Success, s.Failures)
	fmt.Fprintf(&b, "Elapsed: %s\n", s.Elapsed.Round(time.Millisecond))
	fmt.Fprintf(&b, "Latency  p50: %s | p95: %s | p99: %s\n",
		s.P50.Round(time.Microsecond),
		s.P95.Round(time.Microsecond),
		s.P99.Round(time.Microsecond))
	return b.String()
}
