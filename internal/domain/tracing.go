package domain

import "time"

type Span struct {
	TraceID    string            `json:"trace_id"`
	SpanID     string            `json:"span_id"`
	ParentID   string            `json:"parent_id,omitempty"`
	Name       string            `json:"name"`
	StartTime  time.Time         `json:"start_time"`
	EndTime    time.Time         `json:"end_time"`
	Duration   time.Duration     `json:"duration"`
	Attributes map[string]string `json:"attributes,omitempty"`
	Status     string            `json:"status"`
}

type Tracer interface {
	StartSpan(name string) *Span
	EndSpan(span *Span)
	SetAttribute(span *Span, key, value string)
	GetTraceID() string
	GetSpans() []*Span
}
