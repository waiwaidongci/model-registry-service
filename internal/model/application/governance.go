package application

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/ali/go-0821/model-registry-service/internal/model/domain"
)

type Policy struct {
	RequiredMetrics  []string
	MaxAge           time.Duration
	MinimumApprovals int
	AllowPrerelease  bool
}

func (p Policy) Validate(v domain.Version, e domain.Evaluation) []string {
	var issues []string
	if !p.AllowPrerelease {
		sem, _ := domain.ParseSemVer(v.SemVer)
		if sem.Pre != "" {
			issues = append(issues, "prerelease versions are not deployable")
		}
	}
	values := domain.MetricMap(e.Metrics)
	for _, name := range p.RequiredMetrics {
		if _, ok := values[name]; !ok {
			issues = append(issues, "missing required metric: "+name)
		}
	}
	if p.MaxAge > 0 && time.Since(e.CreatedAt) > p.MaxAge {
		issues = append(issues, "evaluation expired")
	}
	sort.Strings(issues)
	return issues
}

type ExpiryScanner struct {
	Repo   domain.Repository
	Policy Policy
}

func (s ExpiryScanner) Expired(v domain.Version, now time.Time) bool {
	return v.ExpiresAt != nil && now.After(*v.ExpiresAt)
}
func (s ExpiryScanner) Scan(ctx context.Context, ids []string) []string {
	var out []string
	for _, id := range ids {
		v, e := s.Repo.GetVersion(ctx, id)
		if e == nil && s.Expired(*v, time.Now()) {
			out = append(out, id)
		}
	}
	return out
}
func CheckOptimisticRevision(current, expected int64) error {
	if current != expected {
		return fmt.Errorf("revision conflict: current=%d expected=%d", current, expected)
	}
	return nil
}
func RequireReason(decision, reason string) error {
	if decision == "rejected" && reason == "" {
		return errors.New("rejection reason required")
	}
	return nil
}
func SelectChampion(candidates []domain.Candidate, scores map[string]float64) (domain.Candidate, error) {
	if len(candidates) == 0 {
		return domain.Candidate{}, errors.New("no candidates")
	}
	best := candidates[0]
	bestScore := scores[best.VersionID]
	for _, c := range candidates[1:] {
		if scores[c.VersionID] > bestScore {
			best = c
			bestScore = scores[c.VersionID]
		}
	}
	best.Role = "champion"
	return best, nil
}
func Replay(events []domain.Event) (string, int64) {
	state := "unknown"
	var seq int64
	sort.Slice(events, func(i, j int) bool { return events[i].Sequence < events[j].Sequence })
	for _, e := range events {
		if e.Sequence <= seq {
			continue
		}
		seq = e.Sequence
		switch e.Type {
		case "version.registered":
			state = "registered"
		case "evaluation.passed":
			state = "evaluated"
		case "evaluation.failed":
			state = "rejected"
		case "version.approved":
			state = "approved"
		case "version.retired":
			state = "retired"
		case "version.rejected":
			state = "rejected"
		case "version.rollback_marked":
			state = "rollback"
		}
	}
	return state, seq
}
