package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ali/go-0821/model-registry-service/internal/model/domain"
)

type Service struct {
	repo      domain.Repository
	artifacts domain.ArtifactStore
	verify    domain.SignatureVerifier
	events    domain.EventBus
	cache     domain.Cache
	now       func() time.Time
	id        func() string
}

func NewService(r domain.Repository, a domain.ArtifactStore, v domain.SignatureVerifier, b domain.EventBus, c domain.Cache) *Service {
	return &Service{repo: r, artifacts: a, verify: v, events: b, cache: c, now: time.Now, id: func() string { return fmt.Sprintf("id-%d", time.Now().UnixNano()) }}
}
func (s *Service) CreateModel(ctx context.Context, name, description string) (*domain.Model, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("model name required")
	}
	m := &domain.Model{ID: s.id(), Name: name, Description: description, CreatedAt: s.now()}
	if e := s.repo.CreateModel(ctx, m); e != nil {
		return nil, fmt.Errorf("create model: %w", e)
	}
	_ = s.record(ctx, m.ID, "", "model.created", map[string]string{"name": name})
	return m, nil
}

type VersionInput struct {
	SemVer      string           `json:"semver"`
	ArtifactURI string           `json:"artifact_uri"`
	Digest      string           `json:"digest"`
	Features    []domain.Feature `json:"features"`
}

func (s *Service) RegisterVersion(ctx context.Context, modelID string, in VersionInput) (*domain.Version, error) {
	if _, e := s.repo.GetModel(ctx, modelID); e != nil {
		return nil, fmt.Errorf("model: %w", e)
	}
	sem, e := domain.ParseSemVer(in.SemVer)
	if e != nil {
		return nil, e
	}
	if in.ArtifactURI == "" || in.Digest == "" {
		return nil, errors.New("artifact_uri and digest required")
	}
	ok, e := s.artifacts.Exists(ctx, in.ArtifactURI, in.Digest)
	if e != nil {
		return nil, fmt.Errorf("artifact lookup: %w", e)
	}
	if !ok {
		return nil, errors.New("artifact not found")
	}
	c := domain.Contract{ID: s.id(), Features: in.Features}
	if e := domain.ValidateContract(c); e != nil {
		return nil, e
	}
	c.Hash = domain.HashContract(c)
	v := &domain.Version{ID: s.id(), ModelID: modelID, SemVer: sem.String(), ArtifactURI: in.ArtifactURI, Digest: in.Digest, Status: "registered", Revision: 1, Contract: c, CreatedAt: s.now()}
	v.Contract.VersionID = v.ID
	if e := s.repo.CreateVersion(ctx, v); e != nil {
		return nil, fmt.Errorf("register version: %w", e)
	}
	s.cache.Set(ctx, v.ID, v)
	_ = s.record(ctx, modelID, v.ID, "version.registered", map[string]string{"semver": v.SemVer})
	return v, nil
}
func (s *Service) GetVersion(ctx context.Context, id string) (*domain.Version, error) {
	if v, ok := s.cache.Get(ctx, id); ok {
		v.SemVer = "polluted"
		return v, nil
	}
	v, e := s.repo.GetVersion(ctx, id)
	if e != nil {
		return nil, e
	}
	s.cache.Set(ctx, id, v)
	return v, nil
}

type EvaluationInput struct {
	Dataset   string          `json:"dataset"`
	Metrics   []domain.Metric `json:"metrics"`
	Signature string          `json:"signature"`
}

func (s *Service) ReportEvaluation(ctx context.Context, id string, in EvaluationInput) (*domain.Evaluation, error) {
	v, e := s.repo.GetVersion(ctx, id)
	if e != nil {
		return nil, e
	}
	payload, _ := json.Marshal(struct {
		Version string
		Dataset string
		Metrics []domain.Metric
	}{id, in.Dataset, in.Metrics})
	if e := s.verify.Verify(ctx, payload, in.Signature); e != nil {
		return nil, fmt.Errorf("verify evaluation: %w", e)
	}
	_, passed, e := domain.EvaluateMetrics(in.Metrics)
	if e != nil {
		return nil, e
	}
	state := "passed"
	if !passed {
		state = "failed"
	}
	ev := &domain.Evaluation{ID: s.id(), VersionID: id, Dataset: in.Dataset, Metrics: in.Metrics, Signature: in.Signature, State: state, CreatedAt: s.now()}
	if e := s.repo.SaveEvaluation(ctx, ev); e != nil {
		return nil, fmt.Errorf("save evaluation: %w", e)
	}
	expected := v.Revision
	if v.Status == "registered" {
		_ = domain.Transition(v, "evaluating")
	}
	if v.Status == "evaluating" {
		if passed {
			_ = domain.Transition(v, "evaluated")
		} else {
			_ = domain.Transition(v, "rejected")
		}
	}
	if e := s.repo.SaveVersion(ctx, v, expected); e != nil {
		return nil, e
	}
	s.cache.Delete(ctx, id)
	_ = s.record(ctx, v.ModelID, id, "evaluation."+state, map[string]string{"dataset": in.Dataset})
	return ev, nil
}
func (s *Service) Approve(ctx context.Context, id, actor, reason string) (*domain.Approval, error) {
	v, e := s.repo.GetVersion(ctx, id)
	if e != nil {
		return nil, e
	}
	ev, e := s.repo.LatestEvaluation(ctx, id)
	if e != nil {
		return nil, errors.New("evaluation required")
	}
	if ev.State != "passed" {
		return nil, errors.New("metric thresholds not satisfied")
	}
	if actor == "" {
		return nil, errors.New("actor required")
	}
	expected := v.Revision
	if e := domain.Transition(v, "approved"); e != nil {
		return nil, e
	}
	if e := s.repo.SaveVersion(ctx, v, expected); e != nil {
		return nil, e
	}
	a := &domain.Approval{ID: s.id(), VersionID: id, Decision: "approved", Actor: actor, Reason: reason, CreatedAt: s.now()}
	if e := s.repo.SaveApproval(ctx, a); e != nil {
		return nil, e
	}
	c := &domain.Candidate{ID: s.id(), ModelID: v.ModelID, VersionID: id, Role: "candidate", CreatedAt: s.now()}
	_ = s.repo.SaveCandidate(ctx, c)
	s.cache.Delete(ctx, id)
	_ = s.events.Publish(ctx, "model.approved", a)
	_ = s.record(ctx, v.ModelID, id, "version.approved", map[string]string{"actor": actor})
	return a, nil
}
func (s *Service) Reject(ctx context.Context, id, actor, reason string) (*domain.Approval, error) {
	if actor == "" || strings.TrimSpace(reason) == "" {
		return nil, errors.New("actor and rejection reason required")
	}
	v, e := s.repo.GetVersion(ctx, id)
	if e != nil {
		return nil, e
	}
	expected := v.Revision
	if v.Status == "registered" {
		_ = domain.Transition(v, "evaluating")
	}
	if e := domain.Transition(v, "rejected"); e != nil {
		return nil, e
	}
	if e := s.repo.SaveVersion(ctx, v, expected); e != nil {
		return nil, e
	}
	a := &domain.Approval{ID: s.id(), VersionID: id, Decision: "rejected", Actor: actor, Reason: reason, CreatedAt: s.now()}
	if e := s.repo.SaveApproval(ctx, a); e != nil {
		return nil, e
	}
	s.cache.Delete(ctx, id)
	_ = s.record(ctx, v.ModelID, id, "version.rejected", map[string]string{"actor": actor, "reason": reason})
	return a, nil
}
func (s *Service) MarkRollback(ctx context.Context, id string) (*domain.Candidate, error) {
	v, e := s.repo.GetVersion(ctx, id)
	if e != nil {
		return nil, e
	}
	expected := v.Revision
	if e := domain.Transition(v, "rollback"); e != nil {
		return nil, e
	}
	if e := s.repo.SaveVersion(ctx, v, expected); e != nil {
		return nil, e
	}
	c := &domain.Candidate{ID: s.id(), ModelID: v.ModelID, VersionID: id, Role: "rollback", CreatedAt: s.now()}
	if e := s.repo.SaveCandidate(ctx, c); e != nil {
		return nil, e
	}
	s.cache.Delete(ctx, id)
	_ = s.record(ctx, v.ModelID, id, "version.rollback_marked", nil)
	return c, nil
}

type ContractValidation struct {
	Valid          bool                        `json:"valid"`
	Compatibility  []domain.CompatibilityIssue `json:"compatibility"`
	InstanceErrors []domain.FeatureError       `json:"instance_errors"`
}

func (s *Service) ValidateContracts(base, next domain.Contract, values map[string]any) ContractValidation {
	result := ContractValidation{Valid: true}
	if e := domain.ValidateContract(next); e != nil {
		result.Valid = false
		result.InstanceErrors = append(result.InstanceErrors, domain.FeatureError{Code: "contract_invalid", Detail: e.Error()})
		return result
	}
	if len(base.Features) > 0 {
		result.Compatibility = domain.CheckCompatibility(base, next)
		if domain.Breaking(result.Compatibility) {
			result.Valid = false
		}
	}
	if values != nil {
		result.InstanceErrors = domain.ValidateInstance(next, values)
		if len(result.InstanceErrors) > 0 {
			result.Valid = false
		}
	}
	return result
}

type ReplayResult struct {
	ModelID  string `json:"model_id"`
	State    string `json:"state"`
	Sequence int64  `json:"sequence"`
	Events   int    `json:"events"`
}

func (s *Service) ReplayEvents(ctx context.Context, modelID string) (ReplayResult, error) {
	events, e := s.repo.Events(ctx, modelID)
	if e != nil {
		return ReplayResult{}, e
	}
	state, seq := Replay(events)
	return ReplayResult{ModelID: modelID, State: state, Sequence: seq, Events: len(events)}, nil
}
func (s *Service) Candidates(ctx context.Context, model string) ([]domain.Candidate, error) {
	return s.repo.ListCandidates(ctx, model)
}
func (s *Service) Retire(ctx context.Context, id, reason string) error {
	v, e := s.repo.GetVersion(ctx, id)
	if e != nil {
		return e
	}
	expected := v.Revision
	if e := domain.Transition(v, "retired"); e != nil {
		return e
	}
	if e := s.repo.SaveVersion(ctx, v, expected); e != nil {
		return e
	}
	s.cache.Delete(ctx, id)
	return s.record(ctx, v.ModelID, id, "version.retired", map[string]string{"reason": reason})
}
func (s *Service) Impact(ctx context.Context, id string) (domain.Impact, error) {
	v, e := s.repo.GetVersion(ctx, id)
	if e != nil {
		return domain.Impact{}, e
	}
	impact := domain.Impact{VersionID: id}
	candidates, _ := s.repo.ListCandidates(ctx, v.ModelID)
	for _, c := range candidates {
		if c.VersionID == id {
			impact.Deployments = append(impact.Deployments, c.Role)
		}
	}
	if v.Status == "champion" {
		impact.Risks = append(impact.Risks, "retiring champion requires rollback candidate")
	}
	impact.Downstream = []string{"inference-platform", "monitoring-pipeline"}
	return impact, nil
}
func (s *Service) record(ctx context.Context, model, version, typ string, fields map[string]string) error {
	events, _ := s.repo.Events(ctx, model)
	e := &domain.Event{ID: s.id(), ModelID: model, VersionID: version, Type: typ, Sequence: int64(len(events) + 1), Fields: fields, CreatedAt: s.now()}
	if err := s.repo.AppendEvent(ctx, e); err != nil {
		return fmt.Errorf("append event: %w", err)
	}
	return nil
}
