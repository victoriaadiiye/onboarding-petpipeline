package query_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	chrepo "github.com/vuifhaolain/onboarding/internal/clickhouse"
	"github.com/vuifhaolain/onboarding/internal/pet"
	"github.com/vuifhaolain/onboarding/internal/query"
)

type mockReader struct {
	pets       []pet.Pet
	pet        pet.Pet
	listErr    error
	getErr     error
	gotSpecies string
	gotLimit   int
	gotID      string
}

func (m *mockReader) List(_ context.Context, species string, limit int) ([]pet.Pet, error) {
	m.gotSpecies = species
	m.gotLimit = limit
	return m.pets, m.listErr
}

func (m *mockReader) GetByID(_ context.Context, id string) (pet.Pet, error) {
	m.gotID = id
	return m.pet, m.getErr
}

func TestHandleList(t *testing.T) {
	samplePets := []pet.Pet{
		{ID: "1", Name: "Biscuit", Species: "cat", IngestedAt: time.Now()},
		{ID: "2", Name: "Rex", Species: "dog", IngestedAt: time.Now()},
	}

	tests := map[string]struct {
		path        string
		pets        []pet.Pet
		wantStatus  int
		wantLen     int
		wantSpecies string
		wantLimit   int
	}{
		"returns all pets": {
			path:       "/pets",
			pets:       samplePets,
			wantStatus: http.StatusOK,
			wantLen:    2,
			wantLimit:  50,
		},
		"empty result returns empty array": {
			path:       "/pets",
			pets:       []pet.Pet{},
			wantStatus: http.StatusOK,
			wantLen:    0,
			wantLimit:  50,
		},
		"respects limit param": {
			path:       "/pets?limit=1",
			pets:       samplePets[:1],
			wantStatus: http.StatusOK,
			wantLen:    1,
			wantLimit:  1,
		},
		"default limit is 50": {
			path:       "/pets",
			pets:       []pet.Pet{},
			wantStatus: http.StatusOK,
			wantLimit:  50,
		},
		"species param passed to reader": {
			path:        "/pets?species=cat",
			pets:        samplePets[:1],
			wantStatus:  http.StatusOK,
			wantLen:     1,
			wantSpecies: "cat",
			wantLimit:   50,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := &mockReader{pets: tt.pets}
			h := query.NewHandler(r)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()

			h.HandleList(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}

			var pets []pet.Pet
			if err := json.NewDecoder(rec.Body).Decode(&pets); err != nil {
				t.Fatalf("decode: %v", err)
			}

			if len(pets) != tt.wantLen {
				t.Errorf("len = %d, want %d", len(pets), tt.wantLen)
			}

			if r.gotSpecies != tt.wantSpecies {
				t.Errorf("species = %q, want %q", r.gotSpecies, tt.wantSpecies)
			}

			if r.gotLimit != tt.wantLimit {
				t.Errorf("limit = %d, want %d", r.gotLimit, tt.wantLimit)
			}
		})
	}
}

func TestHandleGetByID(t *testing.T) {
	tests := map[string]struct {
		id         string
		pet        pet.Pet
		err        error
		wantStatus int
	}{
		"returns pet for known ID": {
			id:         "abc-123",
			pet:        pet.Pet{ID: "abc-123", Name: "Biscuit", Species: "cat"},
			wantStatus: http.StatusOK,
		},
		"returns 404 for unknown ID": {
			id:         "unknown",
			err:        chrepo.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := &mockReader{pet: tt.pet, getErr: tt.err}
			h := query.NewHandler(r)

			mux := http.NewServeMux()
			mux.HandleFunc("GET /pets/{id}", h.HandleGetByID)

			req := httptest.NewRequest(http.MethodGet, "/pets/"+tt.id, nil)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
		})
	}
}
