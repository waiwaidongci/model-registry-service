package domain

import "testing"

func TestSemVerOrderingAndCompatibility(t *testing.T) {
	a, _ := ParseSemVer("1.2.3")
	b, _ := ParseSemVer("1.3.0")
	if a.Compare(b) >= 0 || !a.Compatible(b) {
		t.Fatalf("unexpected semver comparison")
	}
	if got, _ := NextPatch("1.2.3"); got != "1.2.4" {
		t.Fatalf("patch = %s", got)
	}
}

func TestMetricThresholds(t *testing.T) {
	_, ok, err := EvaluateMetrics([]Metric{{Name: "auc", Value: .95, Threshold: .9, Direction: "min"}})
	if err != nil || !ok {
		t.Fatalf("expected metric pass: %v %v", ok, err)
	}
}
