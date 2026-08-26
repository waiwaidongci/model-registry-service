package application

import (
	"context"
	"testing"

	"github.com/ali/go-0821/model-registry-service/internal/model/domain"
	"github.com/ali/go-0821/model-registry-service/internal/model/infrastructure"
)

func testService() *Service {
	return NewService(infrastructure.NewMemoryRepository(), infrastructure.StaticArtifactStore{}, infrastructure.HMACVerifier{Required: false}, &infrastructure.MemoryBus{}, infrastructure.NewMemoryCache())
}
func TestRejectAndReplay(t *testing.T) {
	ctx := context.Background()
	s := testService()
	m, _ := s.CreateModel(ctx, "reject-model", "")
	v, e := s.RegisterVersion(ctx, m.ID, VersionInput{SemVer: "1.0.0", ArtifactURI: "memory://v1", Digest: "sha256:x", Features: []domain.Feature{{Name: "x", Type: "float", Required: true}}})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Reject(ctx, v.ID, "reviewer", "unsafe"); e != nil {
		t.Fatal(e)
	}
	replay, e := s.ReplayEvents(ctx, m.ID)
	if e != nil || replay.State != "rejected" {
		t.Fatalf("replay=%+v err=%v", replay, e)
	}
}
func TestContractValidationAndRollbackMarker(t *testing.T) {
	s := testService()
	base := domain.Contract{Features: []domain.Feature{{Name: "x", Type: "float", Required: true}}}
	next := domain.Contract{Features: []domain.Feature{{Name: "x", Type: "string", Required: true}}}
	if result := s.ValidateContracts(base, next, map[string]any{"x": "ok"}); result.Valid {
		t.Fatal("breaking contract should be invalid")
	}
	ctx := context.Background()
	m, _ := s.CreateModel(ctx, "rollback-model", "")
	v, _ := s.RegisterVersion(ctx, m.ID, VersionInput{SemVer: "1.0.0", ArtifactURI: "memory://v1", Digest: "sha256:x", Features: base.Features})
	_, e := s.ReportEvaluation(ctx, v.ID, EvaluationInput{Dataset: "d", Metrics: []domain.Metric{{Name: "auc", Value: .9, Threshold: .8, Direction: "min"}}})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Approve(ctx, v.ID, "reviewer", ""); e != nil {
		t.Fatal(e)
	}
	candidate, e := s.MarkRollback(ctx, v.ID)
	if e != nil || candidate.Role != "rollback" {
		t.Fatalf("candidate=%+v err=%v", candidate, e)
	}
}
