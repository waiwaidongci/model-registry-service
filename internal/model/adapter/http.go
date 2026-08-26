package adapter

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/ali/go-0821/model-registry-service/internal/model/application"
	"github.com/ali/go-0821/model-registry-service/internal/model/domain"
	"github.com/ali/go-0821/model-registry-service/internal/platform/httpx"
)

type Handler struct{ svc *application.Service }

func NewHandler(s *application.Service) *Handler { return &Handler{svc: s} }
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/v1/models", h.models)
	mux.HandleFunc("/v1/models/", h.modelAction)
	mux.HandleFunc("/v1/versions/", h.versionAction)
	mux.HandleFunc("/v1/candidates", h.candidates)
	mux.HandleFunc("/v1/contracts/validate", h.contractValidate)
	mux.HandleFunc("/v1/models/events/replay", h.replay)
}
func (h *Handler) models(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, errors.New("method not allowed"))
		return
	}
	var in struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if e := httpx.Decode(r, &in); e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	m, e := h.svc.CreateModel(r.Context(), in.Name, in.Description)
	if e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	httpx.JSON(w, 201, m)
}
func (h *Handler) modelAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[3] != "versions" || r.Method != "POST" {
		httpx.Error(w, r, 404, errors.New("route not found"))
		return
	}
	var in application.VersionInput
	if e := httpx.Decode(r, &in); e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	v, e := h.svc.RegisterVersion(r.Context(), parts[2], in)
	if e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	httpx.JSON(w, 201, v)
}
func (h *Handler) versionAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		httpx.Error(w, r, 404, errors.New("route not found"))
		return
	}
	id, action := parts[2], parts[3]
	switch action {
	case "evaluations":
		h.evaluation(w, r, id)
	case "approve":
		h.approve(w, r, id)
	case "reject":
		h.reject(w, r, id)
	case "rollback":
		h.rollback(w, r, id)
	case "retire":
		h.retire(w, r, id)
	case "impact":
		h.impact(w, r, id)
	default:
		httpx.Error(w, r, 404, errors.New("route not found"))
	}
}
func (h *Handler) reject(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, errors.New("method not allowed"))
		return
	}
	var in struct {
		Actor  string `json:"actor"`
		Reason string `json:"reason"`
	}
	if e := httpx.Decode(r, &in); e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	x, e := h.svc.Reject(r.Context(), id, in.Actor, in.Reason)
	if e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	httpx.JSON(w, 200, x)
}
func (h *Handler) rollback(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, errors.New("method not allowed"))
		return
	}
	x, e := h.svc.MarkRollback(r.Context(), id)
	if e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	httpx.JSON(w, 200, x)
}
func (h *Handler) contractValidate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, errors.New("method not allowed"))
		return
	}
	var in struct {
		Base   domain.Contract `json:"base"`
		Next   domain.Contract `json:"next"`
		Values map[string]any  `json:"values"`
	}
	if e := httpx.Decode(r, &in); e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	httpx.JSON(w, 200, h.svc.ValidateContracts(in.Base, in.Next, in.Values))
}
func (h *Handler) replay(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, errors.New("method not allowed"))
		return
	}
	id := r.URL.Query().Get("model_id")
	if id == "" {
		httpx.Error(w, r, 400, errors.New("model_id required"))
		return
	}
	x, e := h.svc.ReplayEvents(r.Context(), id)
	if e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	httpx.JSON(w, 200, x)
}
func (h *Handler) evaluation(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, errors.New("method not allowed"))
		return
	}
	var in application.EvaluationInput
	if e := httpx.Decode(r, &in); e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	ev, e := h.svc.ReportEvaluation(r.Context(), id, in)
	if e != nil {
		status := 400
		if errors.Is(e, domain.ErrSignature) || strings.Contains(e.Error(), "signature") {
			status = 401
		}
		httpx.Error(w, r, status, e)
		return
	}
	httpx.JSON(w, 201, ev)
}
func (h *Handler) approve(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, errors.New("method not allowed"))
		return
	}
	var in struct {
		Actor  string `json:"actor"`
		Reason string `json:"reason"`
	}
	if e := httpx.Decode(r, &in); e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	a, e := h.svc.Approve(r.Context(), id, in.Actor, in.Reason)
	if e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	httpx.JSON(w, 200, a)
}
func (h *Handler) retire(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, errors.New("method not allowed"))
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	_ = httpx.Decode(r, &in)
	if e := h.svc.Retire(r.Context(), id, in.Reason); e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	httpx.JSON(w, 200, map[string]string{"status": "retired"})
}
func (h *Handler) impact(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "GET" {
		httpx.Error(w, r, 405, errors.New("method not allowed"))
		return
	}
	x, e := h.svc.Impact(r.Context(), id)
	if e != nil {
		httpx.Error(w, r, 404, e)
		return
	}
	httpx.JSON(w, 200, x)
}
func (h *Handler) candidates(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
		return
	}
	id := r.URL.Query().Get("model_id")
	if id == "" {
		httpx.Error(w, r, 400, errors.New("model_id required"))
		return
	}
	x, e := h.svc.Candidates(r.Context(), id)
	if e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	httpx.JSON(w, 200, map[string]any{"items": x, "count": len(x)})
}
