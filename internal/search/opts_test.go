package search

import "testing"

func TestPathWeightLongestPrefix(t *testing.T) {
	w := map[string]float64{"Mellékletek/": 0.7, "Mellékletek/Fontos/": 1.2}
	for p, want := range map[string]float64{
		"Mellékletek/a.md": 0.7, "Mellékletek/Fontos/b.md": 1.2, "Dokumentáció/c.md": 1, "Mellékletek": 1,
	} {
		if got := PathWeight(w, p); got != want {
			t.Errorf("PathWeight(%q) = %v, want %v", p, got, want)
		}
	}
}
