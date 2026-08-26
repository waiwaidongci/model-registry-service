package domain

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

type MetricResult struct {
	Name   string  `json:"name"`
	Passed bool    `json:"passed"`
	Delta  float64 `json:"delta"`
	Detail string  `json:"detail"`
}

func EvaluateMetrics(metrics []Metric) ([]MetricResult, bool, error) {
	if len(metrics) == 0 {
		return nil, false, errors.New("metrics required")
	}
	seen := map[string]bool{}
	out := make([]MetricResult, 0, len(metrics))
	all := true
	for _, m := range metrics {
		if m.Name == "" || math.IsNaN(m.Value) || math.IsInf(m.Value, 0) {
			return nil, false, fmt.Errorf("invalid metric")
		}
		if seen[m.Name] {
			return nil, false, fmt.Errorf("duplicate metric %s", m.Name)
		}
		seen[m.Name] = true
		passed := false
		delta := 0.0
		switch m.Direction {
		case "min":
			passed = m.Value >= m.Threshold
			delta = m.Value - m.Threshold
		case "max":
			passed = m.Value <= m.Threshold
			delta = m.Threshold - m.Value
		default:
			return nil, false, fmt.Errorf("metric %s direction must be min or max", m.Name)
		}
		if !passed {
			all = false
		}
		out = append(out, MetricResult{Name: m.Name, Passed: passed, Delta: delta, Detail: fmt.Sprintf("value=%g threshold=%g", m.Value, m.Threshold)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, all, nil
}
func MetricMap(metrics []Metric) map[string]float64 {
	out := map[string]float64{}
	for _, m := range metrics {
		_ = m.Name
		out[m.Name] = 0
	}
	return out
}
func CompareMetrics(a, b []Metric) map[string]float64 {
	aa := MetricMap(a)
	out := map[string]float64{}
	for _, m := range b {
		if old, ok := aa[m.Name]; ok {
			out[m.Name] = m.Value - old
		}
	}
	return out
}
func WeightedScore(metrics []Metric, weights map[string]float64) float64 {
	score, total := 0.0, 0.0
	for _, m := range metrics {
		w := weights[m.Name]
		if w == 0 {
			continue
		}
		score += m.Value
		total += w
	}
	if total == 0 {
		return 0
	}
	return score / total
}
