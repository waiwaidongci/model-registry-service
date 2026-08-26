package domain

import "testing"

func TestPopulationStabilityDoesNotPolluteBase(t *testing.T) {
	base := Distribution{Counts: []float64{100, 200}}
	current := Distribution{Counts: []float64{90, 220}}
	_ = PopulationStability(base, current, 0.1)
	if base.Counts[0] != 100 || base.Counts[1] != 200 {
		t.Fatalf("base counts mutated: %#v", base.Counts)
	}
}

func TestVarianceDoesNotPolluteInput(t *testing.T) {
	v := []float64{1, 2, 3}
	_ = Variance(v)
	if v[0] != 1 {
		t.Fatalf("variance mutated input: %#v", v)
	}
}
