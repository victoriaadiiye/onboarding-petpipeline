package pet

import "testing"

func TestNormalizeSpecies(t *testing.T) {
	tests := map[string]struct {
		input string
		want  string
	}{
		"known cat":      {input: "cat", want: "cat"},
		"known dog":      {input: "dog", want: "dog"},
		"known hamster":  {input: "hamster", want: "hamster"},
		"known rabbit":   {input: "rabbit", want: "rabbit"},
		"known parrot":   {input: "parrot", want: "parrot"},
		"unknown snake":  {input: "snake", want: "other"},
		"unknown lizard": {input: "lizard", want: "other"},
		"empty string":   {input: "", want: "other"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := NormalizeSpecies(tc.input)
			if got != tc.want {
				t.Fatalf("NormalizeSpecies(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestAllSpecies(t *testing.T) {
	all := AllSpecies()
	if len(all) != len(KnownSpecies)+1 {
		t.Fatalf("AllSpecies() returned %d, want %d", len(all), len(KnownSpecies)+1)
	}
	if all[len(all)-1] != "other" {
		t.Fatalf("last element = %q, want \"other\"", all[len(all)-1])
	}
}
