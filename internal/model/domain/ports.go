package domain

import "context"

type Repository interface {
	CreateModel(context.Context, *Model) error
	GetModel(context.Context, string) (*Model, error)
	CreateVersion(context.Context, *Version) error
	GetVersion(context.Context, string) (*Version, error)
	SaveVersion(context.Context, *Version, int64) error
	SaveEvaluation(context.Context, *Evaluation) error
	LatestEvaluation(context.Context, string) (*Evaluation, error)
	SaveApproval(context.Context, *Approval) error
	SaveCandidate(context.Context, *Candidate) error
	ListCandidates(context.Context, string) ([]Candidate, error)
	AppendEvent(context.Context, *Event) error
	Events(context.Context, string) ([]Event, error)
}
type ArtifactStore interface {
	Exists(context.Context, string, string) (bool, error)
}
type EvaluationExecutor interface {
	Submit(context.Context, string, string) (string, error)
}
type SignatureVerifier interface {
	Verify(context.Context, []byte, string) error
}
type EventBus interface {
	Publish(context.Context, string, any) error
}
type Cache interface {
	Get(context.Context, string) (*Version, bool)
	Set(context.Context, string, *Version)
	Delete(context.Context, string)
}
