package httpx

import (
	"context"
	"testing"
)

func TestWithRequestIDPreservesParentValue(t *testing.T) {
	type k string
	var key k = "x"
	parent := context.WithValue(context.Background(), key, "kept")
	got := WithRequestID(parent, "req-1")
	if got.Value(key) != "kept" {
		t.Fatal("parent context value lost")
	}
}

func TestContextRequestID(t *testing.T) {
	ctx := WithRequestID(context.Background(), "req-2")
	if ContextRequestID(ctx) != "req-2" {
		t.Fatalf("request id = %q", ContextRequestID(ctx))
	}
}
