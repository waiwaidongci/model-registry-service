package application

import (
	"context"
	"testing"
	"time"
)

type countExecutor struct {
	calls chan struct{}
}

func (c countExecutor) Submit(context.Context, string, string) (string, error) {
	c.calls <- struct{}{}
	return "ok", nil
}

func TestProcessorSubmitCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := NewProcessor(countExecutor{calls: make(chan struct{}, 1)}, 1)
	if p.Submit(ctx, EvaluationJob{VersionID: "v1", Dataset: "d1"}) {
		t.Fatal("Submit accepted a job with a canceled context")
	}
}

func TestProcessorStartUsesContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	exec := countExecutor{calls: make(chan struct{}, 1)}
	p := NewProcessor(exec, 1)
	p.Start(ctx, 1)
	p.Submit(context.Background(), EvaluationJob{VersionID: "v1", Dataset: "d1"})
	select {
	case <-exec.calls:
		t.Fatal("processor called executor after context cancellation")
	case <-time.After(time.Second):
	}
	p.Stop()
}
