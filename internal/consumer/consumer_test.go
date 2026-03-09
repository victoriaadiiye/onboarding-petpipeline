package consumer_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/vuifhaolain/onboarding/internal/consumer"
	"github.com/vuifhaolain/onboarding/internal/pet"
)

type mockWriter struct {
	inserted pet.Pet
	err      error
}

func (m *mockWriter) Insert(_ context.Context, p pet.Pet) error {
	m.inserted = p
	return m.err
}

func TestHandleMessage(t *testing.T) {
	tests := map[string]struct {
		data       string
		writerErr  error
		wantErr    bool
		wantName   string
	}{
		"valid JSON calls Insert": {
			data:     `{"id":"abc","name":"Biscuit","species":"cat"}`,
			wantErr:  false,
			wantName: "Biscuit",
		},
		"invalid JSON returns error": {
			data:    `not json`,
			wantErr: true,
		},
		"writer error returns error": {
			data:      `{"id":"abc","name":"Biscuit","species":"cat"}`,
			writerErr: errors.New("db down"),
			wantErr:   true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			w := &mockWriter{err: tt.writerErr}
			c := consumer.NewConsumer(w, slog.Default())

			err := c.HandleMessage(context.Background(), []byte(tt.data))

			if tt.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if tt.wantName != "" && w.inserted.Name != tt.wantName {
				t.Errorf("inserted name = %q, want %q", w.inserted.Name, tt.wantName)
			}
		})
	}
}
