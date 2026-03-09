package ingest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vuifhaolain/onboarding/internal/ingest"
	"github.com/vuifhaolain/onboarding/internal/pet"
)

type mockPublisher struct {
	published pet.Pet
	err       error
}

func (m *mockPublisher) Publish(_ context.Context, p pet.Pet) error {
	m.published = p
	return m.err
}

func TestHandler(t *testing.T) {
	tests := map[string]struct {
		body       string
		pubErr     error
		wantStatus int
		wantID     bool
		wantErrMsg string
	}{
		"valid pet returns 201 with id": {
			body:       `{"name":"Biscuit","species":"cat","breed":"tabby","age":4,"weight_kg":5.2}`,
			wantStatus: http.StatusCreated,
			wantID:     true,
		},
		"only required fields returns 201": {
			body:       `{"name":"Biscuit","species":"cat"}`,
			wantStatus: http.StatusCreated,
			wantID:     true,
		},
		"empty body returns 400": {
			body:       ``,
			wantStatus: http.StatusBadRequest,
			wantErrMsg: "invalid JSON body",
		},
		"missing name returns 400": {
			body:       `{"species":"cat"}`,
			wantStatus: http.StatusBadRequest,
			wantErrMsg: "name is required",
		},
		"missing species returns 400": {
			body:       `{"name":"Biscuit"}`,
			wantStatus: http.StatusBadRequest,
			wantErrMsg: "species is required",
		},
		"negative weight returns 400": {
			body:       `{"name":"Biscuit","species":"cat","weight_kg":-1}`,
			wantStatus: http.StatusBadRequest,
			wantErrMsg: "weight_kg must not be negative",
		},
		"publisher error returns 500": {
			body:       `{"name":"Biscuit","species":"cat"}`,
			pubErr:     errors.New("nats down"),
			wantStatus: http.StatusInternalServerError,
			wantErrMsg: "failed to publish message",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			pub := &mockPublisher{err: tt.pubErr}
			h := ingest.NewHandler(pub)

			req := httptest.NewRequest(http.MethodPost, "/ingest", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}

			var resp map[string]any
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if tt.wantID {
				id, ok := resp["id"].(string)
				if !ok || id == "" {
					t.Error("expected non-empty id in response")
				}
				if pub.published.ID == "" {
					t.Error("publisher should receive pet with non-empty ID")
				}
			}

			if tt.wantErrMsg != "" {
				errMsg, _ := resp["error"].(string)
				if errMsg == "" {
					t.Errorf("expected error message containing %q", tt.wantErrMsg)
				}
			}
		})
	}
}
