package logging

import (
	"bytes"
	"encoding/json"
	"log"
	"testing"
)

func TestLogFieldsDoNotMutateInput(t *testing.T) {
	var buf bytes.Buffer
	l := New("info")
	l.base = log.New(&buf, "", 0)
	fields := map[string]any{"request_id": "req-1"}
	l.Info("hello", fields)
	if fields["request_id"] != "req-1" {
		t.Fatalf("fields mutated: %#v", fields)
	}
	if len(fields) != 1 {
		t.Fatalf("unexpected extra fields: %#v", fields)
	}
}

func TestInfoLogsInfoLevel(t *testing.T) {
	var buf bytes.Buffer
	l := New("info")
	l.base = log.New(&buf, "", 0)
	l.Info("hello", nil)
	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out["level"] != "info" {
		t.Fatalf("Info logged level %v", out["level"])
	}
}
