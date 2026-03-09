package pet

// KnownSpecies is the set of species with dedicated streams and tables.
var KnownSpecies = []string{"cat", "dog", "hamster", "rabbit", "parrot"}

var knownSet = func() map[string]bool {
	m := make(map[string]bool, len(KnownSpecies))
	for _, s := range KnownSpecies {
		m[s] = true
	}
	return m
}()

// NormalizeSpecies returns the species if known, or "other" for unknown species.
func NormalizeSpecies(s string) string {
	if knownSet[s] {
		return s
	}
	return "other"
}

// AllSpecies returns all species including the catch-all "other".
func AllSpecies() []string {
	all := make([]string, len(KnownSpecies)+1)
	copy(all, KnownSpecies)
	all[len(KnownSpecies)] = "other"
	return all
}
