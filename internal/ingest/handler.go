package ingest

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/vuifhaolain/onboarding/internal/pet"
)

type Publisher interface {
	Publish(ctx context.Context, p pet.Pet) error
}

type Handler struct {
	publisher Publisher
}

func NewHandler(p Publisher) *Handler {
	return &Handler{publisher: p}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var p pet.Pet
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	if err := p.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	p.ID = uuid.New().String()

	if err := h.publisher.Publish(r.Context(), p); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to publish message"})
		return
	}

	writeJSON(w, http.StatusCreated, p)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
