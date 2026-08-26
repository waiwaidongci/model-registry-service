package application

import (
	"testing"

	"github.com/ali/go-0821/model-registry-service/internal/model/domain"
)

func TestSelectChampionDoesNotPolluteInput(t *testing.T) {
	candidates := []domain.Candidate{
		{ID: "c1", VersionID: "v1", Role: "candidate"},
		{ID: "c2", VersionID: "v2", Role: "candidate"},
	}
	_, _ = SelectChampion(candidates, map[string]float64{"v1": 0.8, "v2": 0.9})
	if candidates[0].Role != "candidate" {
		t.Fatalf("input candidate mutated: %#v", candidates[0])
	}
}

func TestCheckOptimisticRevisionMismatch(t *testing.T) {
	if err := CheckOptimisticRevision(1, 2); err == nil {
		t.Fatal("optimistic revision mismatch accepted")
	}
}
