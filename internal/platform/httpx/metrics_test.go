package httpx

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetricsIncIncrementsCounter(t *testing.T) {
	m := NewMetrics()
	m.Inc("http_requests_total")
	if m.counters["http_requests_total"] != 1 {
		t.Fatalf("counter = %d", m.counters["http_requests_total"])
	}
}

func TestMetricsHandlerFormatsCounters(t *testing.T) {
	m := NewMetrics()
	m.Inc("http_requests_total")
	rec := httptest.NewRecorder()
	m.Handler(rec, httptest.NewRequest("GET", "/metrics", nil))
	if !strings.Contains(rec.Body.String(), "http_requests_total 1") {
		t.Fatalf("unexpected metrics body: %q", rec.Body.String())
	}
}
