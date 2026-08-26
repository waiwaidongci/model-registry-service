package domain

import "testing"

func TestMetricMapValues(t *testing.T) {
	got := MetricMap([]Metric{{Name: "accuracy", Value: 0.9}})
	if got["accuracy"] != 0.9 {
		t.Fatalf("MetricMap value = %v", got["accuracy"])
	}
}

func TestWeightedScoreUsesWeights(t *testing.T) {
	got := WeightedScore([]Metric{{Name: "accuracy", Value: 0.9}}, map[string]float64{"accuracy": 2})
	if got != 0.9 {
		t.Fatalf("WeightedScore = %v", got)
	}
}
