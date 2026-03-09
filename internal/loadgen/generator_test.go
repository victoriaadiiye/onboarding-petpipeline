package loadgen

import (
	"math/rand/v2"
	"testing"
)

func TestGenerate(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 99))

	for range 100 {
		p := Generate(rng)

		if p.Name == "" {
			t.Fatal("name must not be empty")
		}
		if p.Species == "" {
			t.Fatal("species must not be empty")
		}
		if p.Breed == "" {
			t.Fatal("breed must not be empty")
		}
		if p.Age > 20 {
			t.Fatalf("age %d out of range 0-20", p.Age)
		}
		if p.WeightKg < 0.1 || p.WeightKg > 50.0 {
			t.Fatalf("weight_kg %.2f out of range 0.1-50.0", p.WeightKg)
		}
		if err := p.Validate(); err != nil {
			t.Fatalf("generated pet failed validation: %v", err)
		}
	}
}

func TestGenerateVariety(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	species := make(map[string]bool)

	for range 200 {
		p := Generate(rng)
		species[p.Species] = true
	}

	if len(species) < 3 {
		t.Fatalf("expected at least 3 different species, got %d", len(species))
	}
}
