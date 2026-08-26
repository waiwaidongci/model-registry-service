package domain

import "time"

type Model struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
type Feature struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	Required   bool     `json:"required"`
	Min        *float64 `json:"min,omitempty"`
	Max        *float64 `json:"max,omitempty"`
	Categories []string `json:"categories,omitempty"`
}
type Contract struct {
	ID        string    `json:"id"`
	VersionID string    `json:"version_id"`
	Features  []Feature `json:"features"`
	Hash      string    `json:"hash"`
}
type Version struct {
	ID          string     `json:"id"`
	ModelID     string     `json:"model_id"`
	SemVer      string     `json:"semver"`
	ArtifactURI string     `json:"artifact_uri"`
	Digest      string     `json:"digest"`
	Status      string     `json:"status"`
	Revision    int64      `json:"revision"`
	Contract    Contract   `json:"contract"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}
type Metric struct {
	Name      string  `json:"name"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
	Direction string  `json:"direction"`
	Unit      string  `json:"unit,omitempty"`
}
type Evaluation struct {
	ID        string    `json:"id"`
	VersionID string    `json:"version_id"`
	Dataset   string    `json:"dataset"`
	Metrics   []Metric  `json:"metrics"`
	Signature string    `json:"signature"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"created_at"`
}
type Approval struct {
	ID        string    `json:"id"`
	VersionID string    `json:"version_id"`
	Decision  string    `json:"decision"`
	Actor     string    `json:"actor"`
	Reason    string    `json:"reason,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
type Candidate struct {
	ID        string    `json:"id"`
	ModelID   string    `json:"model_id"`
	VersionID string    `json:"version_id"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}
type Event struct {
	ID        string            `json:"id"`
	ModelID   string            `json:"model_id"`
	VersionID string            `json:"version_id,omitempty"`
	Type      string            `json:"type"`
	Sequence  int64             `json:"sequence"`
	Fields    map[string]string `json:"fields"`
	CreatedAt time.Time         `json:"created_at"`
}
type Impact struct {
	VersionID   string   `json:"version_id"`
	Deployments []string `json:"deployments"`
	Downstream  []string `json:"downstream"`
	Risks       []string `json:"risks"`
}

type Retirement struct {
	VersionID string    `json:"version_id"`
	Reason    string    `json:"reason"`
	Actor     string    `json:"actor"`
	CreatedAt time.Time `json:"created_at"`
}
