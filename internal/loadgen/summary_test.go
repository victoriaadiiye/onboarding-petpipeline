package loadgen

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestComputeSummary(t *testing.T) {
	tests := map[string]struct {
		results []Result
		want    Summary
	}{
		"all successes": {
			results: []Result{
				{StatusCode: 201, Latency: 10 * time.Millisecond},
				{StatusCode: 201, Latency: 20 * time.Millisecond},
				{StatusCode: 201, Latency: 30 * time.Millisecond},
				{StatusCode: 201, Latency: 40 * time.Millisecond},
				{StatusCode: 201, Latency: 50 * time.Millisecond},
			},
			want: Summary{
				Total:    5,
				Success:  5,
				Failures: 0,
				P50:      30 * time.Millisecond,
				P95:      40 * time.Millisecond,
				P99:      40 * time.Millisecond,
			},
		},
		"mixed success and failure": {
			results: []Result{
				{StatusCode: 201, Latency: 10 * time.Millisecond},
				{StatusCode: 500, Latency: 5 * time.Millisecond},
				{StatusCode: 201, Latency: 20 * time.Millisecond},
			},
			want: Summary{
				Total:    3,
				Success:  2,
				Failures: 1,
				P50:      10 * time.Millisecond,
				P95:      10 * time.Millisecond,
				P99:      10 * time.Millisecond,
			},
		},
		"all errors": {
			results: []Result{
				{Err: errTest, Latency: 1 * time.Millisecond},
				{Err: errTest, Latency: 2 * time.Millisecond},
			},
			want: Summary{
				Total:    2,
				Success:  0,
				Failures: 2,
				P50:      1 * time.Millisecond,
				P95:      1 * time.Millisecond,
				P99:      1 * time.Millisecond,
			},
		},
		"single result": {
			results: []Result{
				{StatusCode: 201, Latency: 15 * time.Millisecond},
			},
			want: Summary{
				Total:    1,
				Success:  1,
				Failures: 0,
				P50:      15 * time.Millisecond,
				P95:      15 * time.Millisecond,
				P99:      15 * time.Millisecond,
			},
		},
		"empty results": {
			results: nil,
			want:    Summary{},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := Compute(tc.results)
			if diff := cmp.Diff(tc.want, got, cmpopts.IgnoreFields(Summary{}, "Elapsed")); diff != "" {
				t.Errorf("Compute() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSummaryString(t *testing.T) {
	s := Summary{
		Total:    100,
		Success:  95,
		Failures: 5,
		Elapsed:  2 * time.Second,
		P50:      10 * time.Millisecond,
		P95:      50 * time.Millisecond,
		P99:      100 * time.Millisecond,
	}

	out := s.String()

	for _, want := range []string{"Total: 100", "Success: 95", "Failures: 5", "p50", "p95", "p99"} {
		if !strings.Contains(out, want) {
			t.Errorf("summary output missing %q:\n%s", want, out)
		}
	}
}

var errTest = error(errString("test error"))

type errString string

func (e errString) Error() string { return string(e) }
