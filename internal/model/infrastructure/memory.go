package infrastructure

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"

	"github.com/ali/go-0821/model-registry-service/internal/model/domain"
)

type MemoryRepository struct {
	mu          sync.RWMutex
	models      map[string]*domain.Model
	versions    map[string]*domain.Version
	evaluations map[string][]*domain.Evaluation
	approvals   map[string][]*domain.Approval
	candidates  map[string]*domain.Candidate
	events      map[string][]*domain.Event
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{models: map[string]*domain.Model{}, versions: map[string]*domain.Version{}, evaluations: map[string][]*domain.Evaluation{}, approvals: map[string][]*domain.Approval{}, candidates: map[string]*domain.Candidate{}, events: map[string][]*domain.Event{}}
}
func cloneVersion(v *domain.Version) *domain.Version {
	c := *v
	c.Contract.Features = append([]domain.Feature(nil), v.Contract.Features...)
	return &c
}
func (r *MemoryRepository) CreateModel(_ context.Context, m *domain.Model) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, x := range r.models {
		if x.Name == m.Name {
			return errors.New("model name exists")
		}
	}
	c := *m
	r.models[m.ID] = &c
	return nil
}
func (r *MemoryRepository) GetModel(_ context.Context, id string) (*domain.Model, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.models[id]
	if !ok {
		return nil, errors.New("model not found")
	}
	c := *m
	return &c, nil
}
func (r *MemoryRepository) CreateVersion(_ context.Context, v *domain.Version) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, x := range r.versions {
		if x.ModelID == v.ModelID && x.SemVer == v.SemVer {
			return errors.New("version exists")
		}
	}
	r.versions[v.ID] = cloneVersion(v)
	return nil
}
func (r *MemoryRepository) GetVersion(_ context.Context, id string) (*domain.Version, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.versions[id]
	if !ok {
		return nil, errors.New("version not found")
	}
	return cloneVersion(v), nil
}
func (r *MemoryRepository) SaveVersion(_ context.Context, v *domain.Version, expected int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	old, ok := r.versions[v.ID]
	if !ok {
		return errors.New("version not found")
	}
	if old.Revision != expected {
		return fmt.Errorf("concurrent update: expected %d got %d", expected, old.Revision)
	}
	r.versions[v.ID] = cloneVersion(v)
	return nil
}
func (r *MemoryRepository) SaveEvaluation(_ context.Context, e *domain.Evaluation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := *e
	c.Metrics = append([]domain.Metric(nil), e.Metrics...)
	r.evaluations[e.VersionID] = append(r.evaluations[e.VersionID], &c)
	return nil
}
func (r *MemoryRepository) LatestEvaluation(_ context.Context, id string) (*domain.Evaluation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	x := r.evaluations[id]
	if len(x) == 0 {
		return nil, errors.New("evaluation not found")
	}
	c := *x[len(x)-1]
	c.Metrics = append([]domain.Metric(nil), c.Metrics...)
	return &c, nil
}
func (r *MemoryRepository) SaveApproval(_ context.Context, a *domain.Approval) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := *a
	r.approvals[a.VersionID] = append(r.approvals[a.VersionID], &c)
	return nil
}
func (r *MemoryRepository) SaveCandidate(_ context.Context, c *domain.Candidate) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	x := *c
	r.candidates[c.ID] = &x
	return nil
}
func (r *MemoryRepository) ListCandidates(_ context.Context, model string) ([]domain.Candidate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []domain.Candidate
	for _, c := range r.candidates {
		if c.ModelID == model {
			out = append(out, *c)
		}
	}
	return out, nil
}
func (r *MemoryRepository) AppendEvent(_ context.Context, e *domain.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := *e
	c.Fields = map[string]string{}
	for k, v := range e.Fields {
		c.Fields[k] = v
	}
	r.events[e.ModelID] = append(r.events[e.ModelID], &c)
	return nil
}
func (r *MemoryRepository) Events(_ context.Context, id string) ([]domain.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []domain.Event
	for _, e := range r.events[id] {
		out = append(out, *e)
	}
	return out, nil
}

type MemoryCache struct {
	mu    sync.RWMutex
	items map[string]*domain.Version
}

func NewMemoryCache() *MemoryCache { return &MemoryCache{items: map[string]*domain.Version{}} }
func (c *MemoryCache) Get(_ context.Context, id string) (*domain.Version, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.items[id]
	if !ok {
		return nil, false
	}
	return cloneVersion(v), true
}
func (c *MemoryCache) Set(_ context.Context, id string, v *domain.Version) {
	c.mu.Lock()
	c.items[id] = cloneVersion(v)
	c.mu.Unlock()
}
func (c *MemoryCache) Delete(_ context.Context, id string) {
	c.mu.Lock()
	delete(c.items, id)
	c.mu.Unlock()
}

type StaticArtifactStore struct{}

func (StaticArtifactStore) Exists(context.Context, string, string) (bool, error) { return true, nil }

type HMACVerifier struct {
	Secret   string
	Required bool
}

func (v HMACVerifier) Verify(_ context.Context, p []byte, sig string) error {
	if sig == "" && v.Required {
		return errors.New("signature required")
	}
	if !v.Required && sig == "" {
		return nil
	}
	if v.Secret == "" {
		return errors.New("signature verifier is not configured")
	}
	actual, err := hex.DecodeString(sig)
	if err != nil {
		return errors.New("signature must be hexadecimal")
	}
	h := hmac.New(sha256.New, []byte(v.Secret))
	_, _ = h.Write(p)
	if !hmac.Equal(actual, h.Sum(nil)) {
		return errors.New("invalid signature")
	}
	return nil
}

type MemoryBus struct {
	mu     sync.Mutex
	topics []string
}

func (b *MemoryBus) Publish(_ context.Context, t string, _ any) error {
	b.mu.Lock()
	b.topics = append(b.topics, t)
	b.mu.Unlock()
	return nil
}

type StaticExecutor struct{}

func (StaticExecutor) Submit(_ context.Context, v, d string) (string, error) {
	if v == "" || d == "" {
		return "", errors.New("version and dataset required")
	}
	return "evaluation-job-accepted", nil
}
