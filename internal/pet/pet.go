package pet

import (
	"errors"
	"strings"
	"time"
)

type Pet struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Species    string    `json:"species"`
	Breed      string    `json:"breed"`
	Age        uint8     `json:"age"`
	WeightKg   float32   `json:"weight_kg"`
	IngestedAt time.Time `json:"ingested_at,omitempty"`
}

func (p Pet) Validate() error {
	var errs []string

	if strings.TrimSpace(p.Name) == "" {
		errs = append(errs, "name is required")
	}
	if strings.TrimSpace(p.Species) == "" {
		errs = append(errs, "species is required")
	}
	if p.WeightKg < 0 {
		errs = append(errs, "weight_kg must not be negative")
	}

	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}
