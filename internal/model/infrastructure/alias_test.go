package infrastructure

import (
	"context"
	"sync"
	"testing"

	"github.com/ali/go-0821/model-registry-service/internal/model/domain"
)

func TestRepositoryGetVersionReturnsCopy(t *testing.T) {
	r := NewMemoryRepository()
	v := &domain.Version{ID: "v1", SemVer: "1.0.0", Status: "registered", Revision: 1}
	if err := r.CreateVersion(context.Background(), v); err != nil {
		t.Fatal(err)
	}
	got, err := r.GetVersion(context.Background(), "v1")
	if err != nil {
		t.Fatal(err)
	}
	got.SemVer = "polluted"
	again, _ := r.GetVersion(context.Background(), "v1")
	if again.SemVer != "1.0.0" {
		t.Fatalf("repository returned aliased pointer: %q", again.SemVer)
	}
}

func TestCacheGetReturnsCopy(t *testing.T) {
	c := NewMemoryCache()
	v := &domain.Version{ID: "v1", SemVer: "1.0.0"}
	c.Set(context.Background(), "v1", v)
	got, ok := c.Get(context.Background(), "v1")
	if !ok {
		t.Fatal("missing cached version")
	}
	got.SemVer = "polluted"
	again, _ := c.Get(context.Background(), "v1")
	if again.SemVer != "1.0.0" {
		t.Fatalf("cache returned aliased pointer: %q", again.SemVer)
	}
}

func TestCacheSetStoresCopy(t *testing.T) {
	c := NewMemoryCache()
	v := &domain.Version{ID: "v1", SemVer: "1.0.0"}
	c.Set(context.Background(), "v1", v)
	v.SemVer = "polluted"
	got, _ := c.Get(context.Background(), "v1")
	if got.SemVer != "1.0.0" {
		t.Fatalf("cache stored caller pointer: %q", got.SemVer)
	}
}

func TestRepositoryCreateVersionStoresCopy(t *testing.T) {
	r := NewMemoryRepository()
	features := []domain.Feature{{Name: "accuracy", Type: "float"}}
	v := &domain.Version{ID: "v1", SemVer: "1.0.0", Status: "registered", Revision: 1, Contract: domain.Contract{Features: features}}
	if err := r.CreateVersion(context.Background(), v); err != nil {
		t.Fatal(err)
	}
	v.Contract.Features[0].Name = "polluted"
	got, _ := r.GetVersion(context.Background(), "v1")
	if got.Contract.Features[0].Name != "accuracy" {
		t.Fatalf("CreateVersion stored caller pointer: %q", got.Contract.Features[0].Name)
	}
}

func TestRepositorySaveVersionStoresCopy(t *testing.T) {
	r := NewMemoryRepository()
	features := []domain.Feature{{Name: "accuracy", Type: "float"}}
	v := &domain.Version{ID: "v1", SemVer: "1.0.0", Status: "registered", Revision: 1, Contract: domain.Contract{Features: features}}
	if err := r.CreateVersion(context.Background(), v); err != nil {
		t.Fatal(err)
	}
	update := &domain.Version{ID: "v1", SemVer: "1.0.0", Status: "evaluated", Revision: 2, Contract: domain.Contract{Features: features}}
	if err := r.SaveVersion(context.Background(), update, 1); err != nil {
		t.Fatal(err)
	}
	update.Contract.Features[0].Name = "polluted"
	got, _ := r.GetVersion(context.Background(), "v1")
	if got.Contract.Features[0].Name != "accuracy" {
		t.Fatalf("SaveVersion stored caller pointer: %q", got.Contract.Features[0].Name)
	}
}

func TestConcurrentVersionReadWrite(t *testing.T) {
	r := NewMemoryRepository()
	v := &domain.Version{ID: "v1", SemVer: "1.0.0", Status: "registered", Revision: 1}
	if err := r.CreateVersion(context.Background(), v); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			got, _ := r.GetVersion(context.Background(), "v1")
			got.SemVer = "polluted"
		}()
	}
	close(start)
	wg.Wait()
	final, err := r.GetVersion(context.Background(), "v1")
	if err != nil {
		t.Fatal(err)
	}
	if final.SemVer != "1.0.0" {
		t.Fatalf("concurrent writes polluted stored version: %q", final.SemVer)
	}
}
