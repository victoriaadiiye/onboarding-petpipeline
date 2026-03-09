package loadgen

import (
	"math/rand/v2"

	"github.com/vuifhaolain/onboarding/internal/pet"
)

var (
	names = []string{
		"Biscuit", "Mochi", "Luna", "Charlie", "Bella",
		"Max", "Coco", "Buddy", "Daisy", "Rocky",
		"Pepper", "Ginger", "Oreo", "Simba", "Nala",
	}
	species = []string{"cat", "dog", "hamster", "rabbit", "parrot"}
	breeds  = map[string][]string{
		"cat":     {"tabby", "siamese", "persian", "maine coon", "ragdoll"},
		"dog":     {"labrador", "golden retriever", "poodle", "beagle", "corgi"},
		"hamster": {"syrian", "dwarf", "roborovski"},
		"rabbit":  {"holland lop", "mini rex", "lionhead"},
		"parrot":  {"african grey", "cockatiel", "budgie", "macaw"},
	}
)

// Generate returns a randomised but valid pet.Pet.
func Generate(rng *rand.Rand) pet.Pet {
	sp := species[rng.IntN(len(species))]
	br := breeds[sp]
	return pet.Pet{
		Name:     names[rng.IntN(len(names))],
		Species:  sp,
		Breed:    br[rng.IntN(len(br))],
		Age:      uint8(rng.IntN(21)),
		WeightKg: float32(rng.Float64()*49.9 + 0.1),
	}
}
