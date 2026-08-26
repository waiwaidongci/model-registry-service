package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTimeoutPropagatesToHandler(t *testing.T) {
	var deadline time.Time
	h := Middleware{}.timeout(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		d, ok := r.Context().Deadline()
		if ok {
			deadline = d
		}
	}))
	req := httptest.NewRequest("GET", "/", nil)
	h.ServeHTTP(httptest.NewRecorder(), req)
	if deadline.IsZero() {
		t.Fatal("timeout middleware did not propagate a deadline")
	}
}

func TestRequestIDPropagates(t *testing.T) {
	var got string
	h := Middleware{}.requestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = RequestID(r)
	}))
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Request-ID", "req-123")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got != "req-123" {
		t.Fatalf("request ID not propagated: %q", got)
	}
}

func TestRequestIDDefaultPropagates(t *testing.T) {
	var got string
	h := Middleware{}.requestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = RequestID(r)
	}))
	req := httptest.NewRequest("GET", "/", nil)
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got == "" {
		t.Fatal("default request ID missing")
	}
}

var _ = context.Background
