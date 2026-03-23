package observability

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// SpanStatus indicates whether a span completed successfully.
type SpanStatus string

const (
	SpanStatusOK    SpanStatus = "ok"
	SpanStatusError SpanStatus = "error"
)

// Span represents a single unit of traced work.
type Span struct {
	TraceID    string            `json:"trace_id"`
	SpanID     string            `json:"span_id"`
	ParentID   string            `json:"parent_id,omitempty"`
	Operation  string            `json:"operation"`
	StartTime  time.Time         `json:"start_time"`
	EndTime    time.Time         `json:"end_time,omitempty"`
	Duration   int64             `json:"duration_ms,omitempty"`
	Status     SpanStatus        `json:"status,omitempty"`
	Attributes map[string]string `json:"attributes,omitempty"`
	Events     []SpanEvent       `json:"events,omitempty"`
	mu         sync.Mutex
	tracer     *Tracer
}

// SpanEvent is a timestamped annotation on a span.
type SpanEvent struct {
	Name      string            `json:"name"`
	Timestamp time.Time         `json:"timestamp"`
	Attrs     map[string]string `json:"attrs,omitempty"`
}

// SetAttribute adds or updates a span attribute.
func (s *Span) SetAttribute(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Attributes == nil {
		s.Attributes = make(map[string]string)
	}
	s.Attributes[key] = value
}

// AddEvent appends a named event to the span.
func (s *Span) AddEvent(name string, attrs map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Events = append(s.Events, SpanEvent{
		Name:      name,
		Timestamp: time.Now(),
		Attrs:     attrs,
	})
}

// End closes the span, recording its duration and exporting it.
func (s *Span) End(status SpanStatus) {
	s.mu.Lock()
	s.EndTime = time.Now()
	s.Duration = s.EndTime.Sub(s.StartTime).Milliseconds()
	s.Status = status
	s.mu.Unlock()

	if s.tracer != nil {
		s.tracer.export(s)
	}
}

// contextKey is the private key used to store spans in context.
type contextKey struct{}

// Tracer creates and manages spans.
type Tracer struct {
	mu      sync.Mutex
	out     io.Writer
	spans   []*Span
	maxSpans int
}

// NewTracer returns a Tracer that writes exported spans as JSON lines.
func NewTracer(out io.Writer) *Tracer {
	if out == nil {
		out = os.Stderr
	}
	return &Tracer{
		out:      out,
		maxSpans: 10000,
	}
}

// Start creates a new span, optionally as a child of the span in ctx.
func (t *Tracer) Start(ctx context.Context, operation string) (context.Context, *Span) {
	traceID := generateID()
	spanID := generateID()
	parentID := ""

	if parent, ok := ctx.Value(contextKey{}).(*Span); ok && parent != nil {
		traceID = parent.TraceID
		parentID = parent.SpanID
	}

	span := &Span{
		TraceID:   traceID,
		SpanID:    spanID,
		ParentID:  parentID,
		Operation: operation,
		StartTime: time.Now(),
		tracer:    t,
	}

	return context.WithValue(ctx, contextKey{}, span), span
}

// SpanFromContext retrieves the active span from a context.
func SpanFromContext(ctx context.Context) (*Span, bool) {
	span, ok := ctx.Value(contextKey{}).(*Span)
	return span, ok
}

func (t *Tracer) export(span *Span) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if len(t.spans) >= t.maxSpans {
		t.spans = t.spans[1:]
	}
	t.spans = append(t.spans, span)

	data, err := json.Marshal(span)
	if err != nil {
		return
	}
	fmt.Fprintf(t.out, "%s\n", data)
}

// RecentSpans returns the most recent n spans.
func (t *Tracer) RecentSpans(n int) []*Span {
	t.mu.Lock()
	defer t.mu.Unlock()

	if n > len(t.spans) {
		n = len(t.spans)
	}
	result := make([]*Span, n)
	copy(result, t.spans[len(t.spans)-n:])
	return result
}

// generateID produces a simple hex ID without external dependencies.
func generateID() string {
	now := time.Now().UnixNano()
	return fmt.Sprintf("%016x", now^(now>>33))
}
