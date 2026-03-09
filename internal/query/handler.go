package query

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	chrepo "github.com/vuifhaolain/onboarding/internal/clickhouse"
	"github.com/vuifhaolain/onboarding/internal/pet"
)

type PetReader interface {
	List(ctx context.Context, species string, limit int) ([]pet.Pet, error)
	GetByID(ctx context.Context, id string) (pet.Pet, error)
}

type Handler struct {
	reader PetReader
}

func NewHandler(r PetReader) *Handler {
	return &Handler{reader: r}
}

func (h *Handler) HandleList(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}

	species := r.URL.Query().Get("species")

	pets, err := h.reader.List(r.Context(), species, limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to query pets"})
		return
	}

	writeJSON(w, http.StatusOK, pets)
}

func (h *Handler) HandleGetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	p, err := h.reader.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, chrepo.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "pet not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to query pet"})
		return
	}

	writeJSON(w, http.StatusOK, p)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
