package adapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ali/go-0821/model-registry-service/internal/model/application"
	"github.com/ali/go-0821/model-registry-service/internal/model/infrastructure"
)

func TestUnauthorizedSignatureMapsTo401(t *testing.T) {
	repo := infrastructure.NewMemoryRepository()
	svc := application.NewService(repo, infrastructure.StaticArtifactStore{}, infrastructure.HMACVerifier{Secret: "secret", Required: true}, &infrastructure.MemoryBus{}, infrastructure.NewMemoryCache())
	m, err := svc.CreateModel(context.Background(), "model-a", "")
	if err != nil {
		t.Fatal(err)
	}
	v, err := svc.RegisterVersion(context.Background(), m.ID, application.VersionInput{SemVer: "1.0.0", ArtifactURI: "uri", Digest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"})
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(svc)
	mux := http.NewServeMux()
	h.Routes(mux)
	req := httptest.NewRequest("POST", "/v1/versions/"+v.ID+"/evaluations", strings.NewReader(`{"dataset":"d1","metrics":[],"signature":"not-hex"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}
