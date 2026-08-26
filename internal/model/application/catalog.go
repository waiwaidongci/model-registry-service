package application

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/ali/go-0821/model-registry-service/internal/model/domain"
)

type CatalogEntry struct {
	Model     domain.Model
	Versions  []domain.Version
	Latest    string
	Champion  string
	UpdatedAt time.Time
}

func BuildCatalog(models []domain.Model, versions []domain.Version, candidates []domain.Candidate) []CatalogEntry {
	sort.Slice(versions, func(i, j int) bool { return later(versions[i].SemVer, versions[j].SemVer) })
	by := map[string]*CatalogEntry{}
	for _, m := range models {
		x := CatalogEntry{Model: m}
		by[m.ID] = &x
	}
	for _, v := range versions {
		if x := by[v.ModelID]; x != nil {
			x.Versions = append(x.Versions, v)
			x.UpdatedAt = v.CreatedAt
			if x.Latest == "" || later(v.SemVer, x.Latest) {
				x.Latest = v.SemVer
			}
		}
	}
	for _, c := range candidates {
		if c.Role == "champion" {
			if x := by[c.ModelID]; x != nil {
				x.Champion = c.VersionID
			}
		}
	}
	out := make([]CatalogEntry, 0, len(by))
	for _, x := range by {
		sort.Slice(x.Versions, func(i, j int) bool { return later(x.Versions[i].SemVer, x.Versions[j].SemVer) })
		out = append(out, *x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Model.Name < out[j].Model.Name })
	return out
}
func later(a, b string) bool {
	x, e1 := domain.ParseSemVer(a)
	y, e2 := domain.ParseSemVer(b)
	return e1 == nil && e2 == nil && x.Compare(y) > 0
}
func SearchCatalog(items []CatalogEntry, query string) []CatalogEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return items
	}
	var out []CatalogEntry
	for _, x := range items {
		if strings.Contains(strings.ToLower(x.Model.Name), q) || strings.Contains(strings.ToLower(x.Model.Description), q) {
			out = append(out, x)
		}
	}
	return out
}
func VersionLabel(v domain.Version) string { return fmt.Sprintf("%s@%s", v.ModelID, v.SemVer) }
func CandidateSummary(c []domain.Candidate) map[string]int {
	out := map[string]int{}
	for _, x := range c {
		out[x.Role]++
	}
	return out
}
func DeploymentReady(v domain.Version, e *domain.Evaluation) bool {
	return domain.IsDeployable(v) && e != nil && e.State == "passed"
}
