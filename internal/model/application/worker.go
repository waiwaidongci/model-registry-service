package application

import (
	"context"
	"sync"
	"time"

	"github.com/ali/go-0821/model-registry-service/internal/model/domain"
)

type EvaluationJob struct {
	VersionID   string
	Dataset     string
	RequestedAt time.Time
	Attempt     int
}
type Processor struct {
	executor domain.EvaluationExecutor
	queue    chan EvaluationJob
	dead     chan EvaluationJob
	wg       sync.WaitGroup
	stop     chan struct{}
}

func NewProcessor(x domain.EvaluationExecutor, size int) *Processor {
	if size < 1 {
		size = 16
	}
	return &Processor{executor: x, queue: make(chan EvaluationJob, size), dead: make(chan EvaluationJob, size), stop: make(chan struct{})}
}
func (p *Processor) Start(ctx context.Context, workers int) {
	if workers < 1 {
		workers = 1
	}
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go p.loop(ctx)
	}
}
func (p *Processor) loop(ctx context.Context) {
	defer p.wg.Done()
	if ctx.Err() != nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-p.stop:
			return
		case job := <-p.queue:
			if _, e := p.executor.Submit(ctx, job.VersionID, job.Dataset); e != nil {
				job.Attempt++
				if job.Attempt < 4 {
					select {
					case p.queue <- job:
					case <-ctx.Done():
						return
					}
				} else {
					select {
					case p.dead <- job:
					default:
					}
				}
			}
		}
	}
}
func (p *Processor) Submit(ctx context.Context, j EvaluationJob) bool {
	if ctx.Err() != nil {
		return false
	}
	select {
	case p.queue <- j:
		return true
	default:
		return false
	}
}
func (p *Processor) Stop() { close(p.stop); p.wg.Wait() }
func (p *Processor) DeadLetters() []EvaluationJob {
	var out []EvaluationJob
	for {
		select {
		case j := <-p.dead:
			out = append(out, j)
		default:
			return out
		}
	}
}
func RetryBackoff(attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	if attempt > 6 {
		attempt = 6
	}
	return time.Duration(1<<attempt) * time.Second
}

type EventProjector struct {
	mu        sync.Mutex
	states    map[string]string
	sequences map[string]int64
}

func NewEventProjector() *EventProjector {
	return &EventProjector{states: map[string]string{}, sequences: map[string]int64{}}
}
func (p *EventProjector) Apply(e domain.Event) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if e.Sequence <= p.sequences[e.ModelID] {
		return false
	}
	p.sequences[e.ModelID] = e.Sequence
	switch e.Type {
	case "model.created":
		p.states[e.ModelID] = "active"
	case "version.approved":
		p.states[e.VersionID] = "approved"
	case "version.retired":
		p.states[e.VersionID] = "retired"
	}
	return true
}
func (p *EventProjector) State(id string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.states[id]
}
