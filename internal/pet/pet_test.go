package pet_test

import (
	"strings"
	"testing"

	"github.com/vuifhaolain/onboarding/internal/pet"
)

func TestPetValidate(t *testing.T) {
	tests := map[string]struct {
		pet     pet.Pet
		wantErr bool
		errMsgs []string
	}{
		"valid pet with all fields": {
			pet: pet.Pet{
				Name:     "Biscuit",
				Species:  "cat",
				Breed:    "tabby",
				Age:      4,
				WeightKg: 5.2,
			},
			wantErr: false,
		},
		"valid pet with only required fields": {
			pet: pet.Pet{
				Name:    "Unknown",
				Species: "dog",
			},
			wantErr: false,
		},
		"empty name returns error": {
			pet: pet.Pet{
				Species: "cat",
			},
			wantErr: true,
			errMsgs: []string{"name is required"},
		},
		"empty species returns error": {
			pet: pet.Pet{
				Name: "Biscuit",
			},
			wantErr: true,
			errMsgs: []string{"species is required"},
		},
		"whitespace-only name returns error": {
			pet: pet.Pet{
				Name:    "   \t  ",
				Species: "cat",
			},
			wantErr: true,
			errMsgs: []string{"name is required"},
		},
		"whitespace-only species returns error": {
			pet: pet.Pet{
				Name:    "Biscuit",
				Species: "   \t  ",
			},
			wantErr: true,
			errMsgs: []string{"species is required"},
		},
		"both name and species missing returns joined error": {
			pet:     pet.Pet{},
			wantErr: true,
			errMsgs: []string{"name is required", "species is required"},
		},
		"negative weight returns error": {
			pet: pet.Pet{
				Name:     "Biscuit",
				Species:  "cat",
				WeightKg: -1.5,
			},
			wantErr: true,
			errMsgs: []string{"weight_kg must not be negative"},
		},
		"zero weight passes": {
			pet: pet.Pet{
				Name:     "Biscuit",
				Species:  "cat",
				WeightKg: 0,
			},
			wantErr: false,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.pet.Validate()

			if tt.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %q", err)
			}
			if err != nil {
				errStr := err.Error()
				for _, msg := range tt.errMsgs {
					if !strings.Contains(errStr, msg) {
						t.Errorf("error %q does not contain %q", errStr, msg)
					}
				}
			}
		})
	}
}
