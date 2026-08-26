package application

import (
	"context"
	"testing"

	"github.com/ali/go-0821/model-registry-service/internal/model/domain"
	"github.com/ali/go-0821/model-registry-service/internal/model/infrastructure"
)

func TestServiceGetVersionDoesNotPollute(t *testing.T) {
	repo := infrastructure.NewMemoryRepository()
	svc := NewService(repo, infrastructure.StaticArtifactStore{}, infrastructure.HMACVerifier{}, &infrastructure.MemoryBus{}, infrastructure.NewMemoryCache())
	v := &domain.Version{ID: "v1", ModelID: "m1", SemVer: "1.0.0", Status: "registered", Revision: 1}
	if err := repo.CreateVersion(context.Background(), v); err != nil {
		t.Fatal(err)
	}
	svc.cache.Set(context.Background(), "v1", v)
	got, err := svc.GetVersion(context.Background(), "v1")
	if err != nil {
		t.Fatal(err)
	}
	if got.SemVer != "1.0.0" {
		t.Fatalf("service polluted cached version: %q", got.SemVer)
	}
}
