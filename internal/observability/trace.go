// Package observability provides distributed tracing for GoMeta.
//
// This file implements a simplified distributed tracing system that tracks
// execution flow across modules, pipelines, and plugins. It provides:
//   - Trace context propagation
//   - Span creation and management
//   - Parent-child span relationships
//   - Span attributes and events
//   - Trace collection and export
package observability

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// SpanKind represents the kind of span.
type SpanKind string

const (
	// SpanKindInternal represents an internal operation.
	SpanKindInternal SpanKind = "internal"

	// SpanKindServer represents a server operation.
	SpanKindServer SpanKind = "server"

	// SpanKindClient represents a client operation.
	SpanKindClient SpanKind = "client"

	// SpanKindProducer represents a message producer.
	SpanKindProducer SpanKind = "producer"

	// SpanKindConsumer represents a message consumer.
	SpanKindConsumer SpanKind = "consumer"
)

// SpanStatus represents the status of a span.
type SpanStatus string

const (
	// SpanStatusUnset means the status is unset.
	SpanStatusUnset SpanStatus = "unset"

	// SpanStatusOK means the operation completed successfully.
	SpanStatusOK SpanStatus = "ok"

	// SpanStatusError means the operation failed.
	SpanStatusError SpanStatus = "error"
)

// TraceContext carries trace information across execution boundaries.
//
// It includes trace ID, span ID, and sampling decision. This context
// should be propagated through the execution flow to maintain parent-child
// relationships between spans.
type TraceContext struct {
	TraceID  string // Unique identifier for the entire trace
	SpanID   string // Unique identifier for this span
	ParentID string // Parent span ID (empty for root spans)
	Sampled  bool   // Whether this trace is sampled
}

// Span represents a unit of work in a distributed trace.
//
// Spans track timing, attributes, events, and status. They form a tree
// structure through parent-child relationships.
type Span struct {
	mu sync.Mutex

	// Identity
	TraceID  string
	SpanID   string
	ParentID string
	Name     string

	// Timing
	StartTime time.Time
	EndTime   time.Time
	Duration  time.Duration

	// Classification
	Kind   SpanKind
	Status SpanStatus

	// Metadata
	Attributes map[string]interface{}
	Events     []SpanEvent
	Error      string
}

// SpanEvent represents a point-in-time event within a span.
type SpanEvent struct {
	Name       string
	Timestamp  time.Time
	Attributes map[string]interface{}
}

// TraceCollector collects and manages spans.
//
// It provides thread-safe storage for active and completed spans,
// and supports querying spans by trace ID.
type TraceCollector struct {
	mu             sync.RWMutex
	activeSpans    map[string]*Span    // spanID -> span
	completedSpans map[string]*Span    // spanID -> span
	traceIndex     map[string][]string // traceID -> []spanID
	maxSpans       int                 // Maximum number of completed spans to keep
}

// NewTraceCollector creates a new trace collector.
//
// Parameters:
//   - maxSpans: Maximum number of completed spans to keep (0 = unlimited)
//
// Returns:
//   - *TraceCollector: Initialized collector ready for use
//
// Example:
//
//	collector := NewTraceCollector(10000)
//	defer collector.Flush()
func NewTraceCollector(maxSpans int) *TraceCollector {
	return &TraceCollector{
		activeSpans:    make(map[string]*Span),
		completedSpans: make(map[string]*Span),
		traceIndex:     make(map[string][]string),
		maxSpans:       maxSpans,
	}
}

// StartSpan creates and starts a new span.
//
// Parameters:
//   - ctx: Parent context (may contain trace context)
//   - name: Span name (e.g., "module.process", "pipeline.execute")
//   - kind: Span kind
//
// Returns:
//   - context.Context: New context with trace context
//   - *Span: Started span
//
// Example:
//
//	ctx, span := collector.StartSpan(ctx, "module.init", SpanKindInternal)
//	defer span.End()
func (tc *TraceCollector) StartSpan(ctx context.Context, name string, kind SpanKind) (context.Context, *Span) {
	// Extract parent trace context
	traceCtx := ExtractTraceContext(ctx)

	// Generate new span
	span := &Span{
		Name:       name,
		StartTime:  time.Now(),
		Kind:       kind,
		Status:     SpanStatusUnset,
		Attributes: make(map[string]interface{}),
		Events:     make([]SpanEvent, 0),
	}

	// Set trace IDs
	if traceCtx != nil {
		// Continue existing trace
		span.TraceID = traceCtx.TraceID
		span.ParentID = traceCtx.SpanID
		span.SpanID = generateID()
	} else {
		// Start new trace
		span.TraceID = generateID()
		span.SpanID = generateID()
		span.ParentID = ""
	}

	// Store as active span
	tc.mu.Lock()
	tc.activeSpans[span.SpanID] = span
	tc.mu.Unlock()

	// Create new trace context
	newTraceCtx := &TraceContext{
		TraceID:  span.TraceID,
		SpanID:   span.SpanID,
		ParentID: span.ParentID,
		Sampled:  true,
	}

	// Inject into context
	newCtx := InjectTraceContext(ctx, newTraceCtx)

	return newCtx, span
}

// End completes a span and records its duration.
//
// Thread-safe: Can be called concurrently.
func (s *Span) End() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.EndTime.IsZero() {
		// Already ended
		return
	}

	s.EndTime = time.Now()
	s.Duration = s.EndTime.Sub(s.StartTime)

	// Set default status if unset
	if s.Status == SpanStatusUnset {
		s.Status = SpanStatusOK
	}
}

// SetAttribute sets an attribute on the span.
//
// Attributes provide additional metadata about the span
// (e.g., module name, error code, user ID).
//
// Thread-safe: Can be called concurrently.
func (s *Span) SetAttribute(key string, value interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Attributes[key] = value
}

// SetAttributes sets multiple attributes at once.
//
// Thread-safe: Can be called concurrently.
func (s *Span) SetAttributes(attrs map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for k, v := range attrs {
		s.Attributes[k] = v
	}
}

// AddEvent adds a time-stamped event to the span.
//
// Events represent significant moments during span execution
// (e.g., "cache hit", "validation failed", "retry attempt").
//
// Thread-safe: Can be called concurrently.
//
// Example:
//
//	span.AddEvent("cache_miss", map[string]interface{}{
//	    "key": "user:123",
//	})
func (s *Span) AddEvent(name string, attrs map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	event := SpanEvent{
		Name:       name,
		Timestamp:  time.Now(),
		Attributes: attrs,
	}

	s.Events = append(s.Events, event)
}

// SetStatus sets the final status of the span.
//
// Thread-safe: Can be called concurrently.
func (s *Span) SetStatus(status SpanStatus, errorMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Status = status
	s.Error = errorMsg
}

// RecordError records an error in the span and sets status to error.
//
// Thread-safe: Can be called concurrently.
func (s *Span) RecordError(err error) {
	if err == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.Status = SpanStatusError
	s.Error = err.Error()
	s.Attributes["error"] = true
	s.Attributes["error.message"] = err.Error()
}

// CompleteSpan moves a span from active to completed.
//
// This should be called after span.End() to make the span
// available for querying and export.
//
// Thread-safe: Can be called concurrently.
func (tc *TraceCollector) CompleteSpan(span *Span) {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	// Remove from active
	delete(tc.activeSpans, span.SpanID)

	// Add to completed
	tc.completedSpans[span.SpanID] = span

	// Update trace index
	spanIDs := tc.traceIndex[span.TraceID]
	spanIDs = append(spanIDs, span.SpanID)
	tc.traceIndex[span.TraceID] = spanIDs

	// Enforce max spans limit
	if tc.maxSpans > 0 && len(tc.completedSpans) > tc.maxSpans {
		tc.evictOldestSpan()
	}
}

// evictOldestSpan removes the oldest completed span.
// Must be called with tc.mu held.
func (tc *TraceCollector) evictOldestSpan() {
	var oldestSpan *Span
	var oldestID string

	for id, span := range tc.completedSpans {
		if oldestSpan == nil || span.StartTime.Before(oldestSpan.StartTime) {
			oldestSpan = span
			oldestID = id
		}
	}

	if oldestSpan != nil {
		delete(tc.completedSpans, oldestID)

		// Remove from trace index
		spanIDs := tc.traceIndex[oldestSpan.TraceID]
		for i, id := range spanIDs {
			if id == oldestID {
				tc.traceIndex[oldestSpan.TraceID] = append(spanIDs[:i], spanIDs[i+1:]...)
				break
			}
		}

		// Remove empty trace index entry
		if len(tc.traceIndex[oldestSpan.TraceID]) == 0 {
			delete(tc.traceIndex, oldestSpan.TraceID)
		}
	}
}

// GetSpan retrieves a span by ID.
//
// Thread-safe: Can be called concurrently.
//
// Returns:
//   - *Span: The span if found
//   - bool: True if found, false otherwise
func (tc *TraceCollector) GetSpan(spanID string) (*Span, bool) {
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	// Check active spans first
	if span, exists := tc.activeSpans[spanID]; exists {
		return span, true
	}

	// Check completed spans
	span, exists := tc.completedSpans[spanID]
	return span, exists
}

// GetTraceSpans retrieves all spans for a trace.
//
// Thread-safe: Can be called concurrently.
//
// Returns:
//   - []*Span: List of spans in the trace
func (tc *TraceCollector) GetTraceSpans(traceID string) []*Span {
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	spanIDs, exists := tc.traceIndex[traceID]
	if !exists {
		return []*Span{}
	}

	spans := make([]*Span, 0, len(spanIDs))
	for _, id := range spanIDs {
		if span, ok := tc.completedSpans[id]; ok {
			spans = append(spans, span)
		}
	}

	return spans
}

// GetAllSpans retrieves all completed spans.
//
// Thread-safe: Can be called concurrently.
func (tc *TraceCollector) GetAllSpans() []*Span {
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	spans := make([]*Span, 0, len(tc.completedSpans))
	for _, span := range tc.completedSpans {
		spans = append(spans, span)
	}

	return spans
}

// GetActiveSpanCount returns the number of active spans.
//
// Thread-safe: Can be called concurrently.
func (tc *TraceCollector) GetActiveSpanCount() int {
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	return len(tc.activeSpans)
}

// GetCompletedSpanCount returns the number of completed spans.
//
// Thread-safe: Can be called concurrently.
func (tc *TraceCollector) GetCompletedSpanCount() int {
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	return len(tc.completedSpans)
}

// Flush removes all spans.
//
// This is primarily useful for testing. In production, spans should
// be exported and then removed.
//
// Thread-safe: Can be called concurrently.
func (tc *TraceCollector) Flush() {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	tc.activeSpans = make(map[string]*Span)
	tc.completedSpans = make(map[string]*Span)
	tc.traceIndex = make(map[string][]string)
}

// Context key for trace context
type traceContextKey struct{}

// InjectTraceContext injects trace context into a Go context.
//
// Parameters:
//   - ctx: Parent context
//   - traceCtx: Trace context to inject
//
// Returns:
//   - context.Context: New context with trace context
func InjectTraceContext(ctx context.Context, traceCtx *TraceContext) context.Context {
	return context.WithValue(ctx, traceContextKey{}, traceCtx)
}

// ExtractTraceContext extracts trace context from a Go context.
//
// Parameters:
//   - ctx: Context to extract from
//
// Returns:
//   - *TraceContext: Extracted trace context, or nil if not present
func ExtractTraceContext(ctx context.Context) *TraceContext {
	if ctx == nil {
		return nil
	}

	val := ctx.Value(traceContextKey{})
	if val == nil {
		return nil
	}

	traceCtx, ok := val.(*TraceContext)
	if !ok {
		return nil
	}

	return traceCtx
}

// generateID generates a random hex ID.
func generateID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to time-based ID
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}
