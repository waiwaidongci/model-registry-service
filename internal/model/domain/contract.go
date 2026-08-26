package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type CompatibilityIssue struct {
	Feature  string `json:"feature"`
	Code     string `json:"code"`
	Detail   string `json:"detail"`
	Breaking bool   `json:"breaking"`
}

func ValidateContract(c Contract) error {
	seen := map[string]bool{}
	for _, f := range c.Features {
		if strings.TrimSpace(f.Name) == "" {
			return fmt.Errorf("feature name required")
		}
		if seen[f.Name] {
			return fmt.Errorf("duplicate feature %s", f.Name)
		}
		seen[f.Name] = true
		if !validFeatureType(f.Type) {
			return fmt.Errorf("unsupported type %s", f.Type)
		}
		if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
			return fmt.Errorf("invalid range for %s", f.Name)
		}
	}
	return nil
}
func validFeatureType(t string) bool {
	switch t {
	case "int", "float", "string", "bool", "timestamp", "vector":
		return true
	}
	return false
}
func HashContract(c Contract) string {
	features := append([]Feature(nil), c.Features...)
	sort.Slice(features, func(i, j int) bool { return features[i].Name < features[j].Name })
	b, _ := json.Marshal(features)
	x := sha256.Sum256(b)
	return hex.EncodeToString(x[:])
}
func CheckCompatibility(old, new Contract) []CompatibilityIssue {
	next := map[string]Feature{}
	for _, f := range new.Features {
		next[f.Name] = f
	}
	var out []CompatibilityIssue
	for _, o := range old.Features {
		n, ok := next[o.Name]
		if !ok {
			out = append(out, CompatibilityIssue{Feature: o.Name, Code: "removed", Detail: "feature removed", Breaking: o.Required})
			continue
		}
		if o.Type != n.Type {
			out = append(out, CompatibilityIssue{Feature: o.Name, Code: "type_changed", Detail: o.Type + " -> " + n.Type, Breaking: true})
		}
		if !o.Required && n.Required {
			out = append(out, CompatibilityIssue{Feature: o.Name, Code: "required", Detail: "optional feature became required", Breaking: true})
		}
		if rangeNarrowed(o, n) {
			out = append(out, CompatibilityIssue{Feature: o.Name, Code: "range_narrowed", Detail: "numeric range narrowed", Breaking: true})
		}
	}
	for _, n := range new.Features {
		found := false
		for _, o := range old.Features {
			if o.Name == n.Name {
				found = true
				break
			}
		}
		if !found && n.Required {
			out = append(out, CompatibilityIssue{Feature: n.Name, Code: "required_added", Detail: "new required feature", Breaking: true})
		}
	}
	return out
}
func rangeNarrowed(a, b Feature) bool {
	if a.Min != nil && b.Min != nil && *b.Min > *a.Min {
		return true
	}
	if a.Max != nil && b.Max != nil && *b.Max < *a.Max {
		return true
	}
	return false
}
func Breaking(issues []CompatibilityIssue) bool {
	for _, i := range issues {
		if i.Breaking {
			return true
		}
	}
	return false
}
