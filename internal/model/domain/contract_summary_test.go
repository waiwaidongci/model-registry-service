package domain

import "testing"

func TestContractSummaryNoPanic(t *testing.T) {
	c := Contract{Features: []Feature{{Name: "accuracy", Type: "float", Required: true}}}
	summary := ContractSummary(c)
	if summary["total"] != 1 || summary["required"] != 1 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
}

func TestValidateInstanceNoPanic(t *testing.T) {
	c := Contract{Features: []Feature{{Name: "accuracy", Type: "float", Required: true}}}
	_ = ValidateInstance(c, map[string]any{"accuracy": 0.9})
}
