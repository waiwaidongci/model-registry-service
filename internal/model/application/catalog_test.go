package application

import (
	"testing"

	"github.com/ali/go-0821/model-registry-service/internal/model/domain"
)

func TestCatalogSortDoesNotPolluteInput(t *testing.T) {
	versions := []domain.Version{
		{ModelID: "m1", SemVer: "1.0.0"},
		{ModelID: "m1", SemVer: "2.0.0"},
	}
	_ = BuildCatalog([]domain.Model{{ID: "m1", Name: "m"}}, versions, nil)
	if versions[0].SemVer != "1.0.0" || versions[1].SemVer != "2.0.0" {
		t.Fatalf("input versions polluted: %#v", versions)
	}
}

func TestSearchCatalogEmptyQueryReturnsCopy(t *testing.T) {
	items := []CatalogEntry{{Model: domain.Model{ID: "m1", Name: "m"}}}
	out := SearchCatalog(items, "")
	out[0].Model.Name = "changed"
	if items[0].Model.Name != "m" {
		t.Fatal("empty-query search returned original slice")
	}
}
