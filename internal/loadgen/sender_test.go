package loadgen

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vuifhaolain/onboarding/internal/pet"
)

func TestHTTPSender(t *testing.T) {
	tests := map[string]struct {
		handler    http.HandlerFunc
		wantStatus int
		wantErr    bool
	}{
		"success 201": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusCreated)
			},
			wantStatus: 201,
		},
		"server error 500": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			wantStatus: 500,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()

			sender := NewHTTPSender(srv.URL, srv.Client())
			result := sender.Send(context.Background(), pet.Pet{
				Name:    "Test",
				Species: "cat",
			})

			if tc.wantErr && result.Err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tc.wantErr && result.Err != nil {
				t.Fatalf("unexpected error: %v", result.Err)
			}
			if result.StatusCode != tc.wantStatus {
				t.Fatalf("got status %d, want %d", result.StatusCode, tc.wantStatus)
			}
			if result.Latency <= 0 {
				t.Fatal("latency should be positive")
			}
		})
	}
}

func TestHTTPSenderUnreachable(t *testing.T) {
	sender := NewHTTPSender("http://127.0.0.1:1", http.DefaultClient)
	result := sender.Send(context.Background(), pet.Pet{Name: "Test", Species: "cat"})

	if result.Err == nil {
		t.Fatal("expected error for unreachable host")
	}
}

func TestHTTPSenderSendsJSON(t *testing.T) {
	var received pet.Pet
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("content-type = %q, want application/json", ct)
		}
		json.NewDecoder(r.Body).Decode(&received)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	sender := NewHTTPSender(srv.URL, srv.Client())
	p := pet.Pet{Name: "Biscuit", Species: "cat", Breed: "tabby", Age: 3, WeightKg: 4.5}
	sender.Send(context.Background(), p)

	if received.Name != "Biscuit" {
		t.Errorf("received name = %q, want Biscuit", received.Name)
	}
}

func TestDryRunSender(t *testing.T) {
	var buf bytes.Buffer
	sender := NewDryRunSender(&buf)

	p := pet.Pet{Name: "Mochi", Species: "dog", Breed: "shiba", Age: 2, WeightKg: 9.0}
	result := sender.Send(context.Background(), p)

	if result.Err != nil {
		t.Fatalf("unexpected error: %v", result.Err)
	}
	if result.StatusCode != 200 {
		t.Fatalf("got status %d, want 200", result.StatusCode)
	}

	var got pet.Pet
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\nraw: %s", err, buf.String())
	}
	if got.Name != "Mochi" {
		t.Errorf("got name %q, want Mochi", got.Name)
	}
}
