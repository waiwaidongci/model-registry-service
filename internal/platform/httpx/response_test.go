package httpx

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJSONSetsContentType(t *testing.T) {
	rec := httptest.NewRecorder()
	JSON(rec, 200, map[string]string{"ok": "true"})
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q", got)
	}
}

func TestDecodeClosesBody(t *testing.T) {
	var got map[string]any
	body := &trackingBody{Reader: strings.NewReader(`{"a":1}`)}
	req := httptestRequest(body)
	if err := Decode(req, &got); err != nil {
		t.Fatal(err)
	}
	if !body.closed {
		t.Fatal("body was not closed")
	}
}

type trackingBody struct {
	io.Reader
	closed bool
}

func (b *trackingBody) Close() error { b.closed = true; return nil }

func httptestRequest(body *trackingBody) *http.Request { return httptest.NewRequest("POST", "/", body) }
