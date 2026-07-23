package tracing

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type InMemoryTracer struct {
	spans   []*domain.Span
	traceID string
	mu      sync.RWMutex
}

func NewInMemoryTracer() *InMemoryTracer {
	return &InMemoryTracer{
		spans:   make([]*domain.Span, 0),
		traceID: generateID(),
	}
}

func (t *InMemoryTracer) StartSpan(name string) *domain.Span {
	t.mu.Lock()
	defer t.mu.Unlock()

	span := &domain.Span{
		TraceID:    t.traceID,
		SpanID:     generateID(),
		Name:       name,
		StartTime:  time.Now(),
		Attributes: make(map[string]string),
		Status:     "OK",
	}

	t.spans = append(t.spans, span)
	return span
}

func (t *InMemoryTracer) EndSpan(span *domain.Span) {
	t.mu.Lock()
	defer t.mu.Unlock()

	span.EndTime = time.Now()
	span.Duration = span.EndTime.Sub(span.StartTime)
}

func (t *InMemoryTracer) SetAttribute(span *domain.Span, key, value string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	span.Attributes[key] = value
}

func (t *InMemoryTracer) GetTraceID() string {
	return t.traceID
}

func (t *InMemoryTracer) GetSpans() []*domain.Span {
	t.mu.RLock()
	defer t.mu.RUnlock()

	spans := make([]*domain.Span, len(t.spans))
	copy(spans, t.spans)
	return spans
}

func (t *InMemoryTracer) GetSpanByID(spanID string) *domain.Span {
	t.mu.RLock()
	defer t.mu.RUnlock()

	for _, span := range t.spans {
		if span.SpanID == spanID {
			return span
		}
	}
	return nil
}

func (t *InMemoryTracer) GetTotalDuration() time.Duration {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if len(t.spans) == 0 {
		return 0
	}

	var total time.Duration
	for _, span := range t.spans {
		if !span.EndTime.IsZero() {
			total += span.Duration
		}
	}
	return total
}

func (t *InMemoryTracer) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.spans = make([]*domain.Span, 0)
	t.traceID = generateID()
}

func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
