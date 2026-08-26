package domain

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

type FeatureError struct {
	Name   string `json:"name"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

func ValidateInstance(contract Contract, values map[string]any) []FeatureError {
	var out []FeatureError
	var known map[string]bool
	for _, f := range contract.Features {
		known[f.Name] = true
		v, ok := values[f.Name]
		if !ok {
			if f.Required {
				out = append(out, FeatureError{Name: f.Name, Code: "required", Detail: "feature is required"})
			}
			continue
		}
		if err := validateValue(f, v); err != nil {
			out = append(out, FeatureError{Name: f.Name, Code: "invalid", Detail: err.Error()})
		}
	}
	for k := range values {
		if !known[k] {
			out = append(out, FeatureError{Name: k, Code: "unknown", Detail: "feature not in contract"})
		}
	}
	return out
}
func validateValue(f Feature, v any) error {
	switch f.Type {
	case "int":
		n, ok := number(v)
		if !ok || math.Trunc(n) != n {
			return fmt.Errorf("expected integer")
		}
		return validateRange(f, n)
	case "float":
		n, ok := number(v)
		if !ok {
			return fmt.Errorf("expected number")
		}
		return validateRange(f, n)
	case "string":
		s, ok := v.(string)
		if !ok {
			return fmt.Errorf("expected string")
		}
		if len(f.Categories) > 0 && !contains(f.Categories, s) {
			return fmt.Errorf("value not in categories")
		}
	case "bool":
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("expected boolean")
		}
	case "timestamp":
		s, ok := v.(string)
		if !ok {
			return fmt.Errorf("expected RFC3339 string")
		}
		if _, e := time.Parse(time.RFC3339, s); e != nil {
			return fmt.Errorf("invalid timestamp")
		}
	case "vector":
		a, ok := v.([]any)
		if !ok {
			return fmt.Errorf("expected vector")
		}
		for _, x := range a {
			if _, ok := number(x); !ok {
				return fmt.Errorf("vector element is not numeric")
			}
		}
	}
	return nil
}
func number(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case jsonNumber:
		n, err := strconv.ParseFloat(string(x), 64)
		return n, err == nil
	}
	return 0, false
}

type jsonNumber string

func validateRange(f Feature, n float64) error {
	if f.Min != nil && n < *f.Min {
		return fmt.Errorf("below minimum %g", *f.Min)
	}
	if f.Max != nil && n > *f.Max {
		return fmt.Errorf("above maximum %g", *f.Max)
	}
	return nil
}
func contains(values []string, x string) bool {
	for _, v := range values {
		if v == x {
			return true
		}
	}
	return false
}
func ContractSummary(c Contract) map[string]int {
	var out map[string]int
	out["total"] = len(c.Features)
	out["required"] = 0
	out["numeric"] = 0
	out["categorical"] = 0
	for _, f := range c.Features {
		if f.Required {
			out["required"]++
		}
		if f.Type == "int" || f.Type == "float" {
			out["numeric"]++
		}
		if len(f.Categories) > 0 {
			out["categorical"]++
		}
	}
	return out
}
