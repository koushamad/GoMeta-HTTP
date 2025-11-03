package events

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// PatternFilter matches events based on glob patterns
type PatternFilter struct {
	pattern string
	regex   *regexp.Regexp
}

// NewPatternFilter creates a new pattern filter
// Supports glob patterns: * matches any sequence, ? matches single character
func NewPatternFilter(pattern string) *PatternFilter {
	// Convert glob pattern to regex
	regexPattern := globToRegex(pattern)
	regex := regexp.MustCompile(regexPattern)

	return &PatternFilter{
		pattern: pattern,
		regex:   regex,
	}
}

// Match checks if event name matches the pattern
func (f *PatternFilter) Match(event Event) bool {
	return f.regex.MatchString(event.GetName())
}

// Transform returns the event unchanged
func (f *PatternFilter) Transform(event Event) Event {
	return event
}

// String returns the string representation
func (f *PatternFilter) String() string {
	return fmt.Sprintf("PatternFilter(%s)", f.pattern)
}

// globToRegex converts glob pattern to regex
func globToRegex(pattern string) string {
	// Escape regex special characters except * and ?
	pattern = regexp.QuoteMeta(pattern)
	// Convert escaped glob patterns to regex
	pattern = strings.ReplaceAll(pattern, `\*`, `.*`)
	pattern = strings.ReplaceAll(pattern, `\?`, `.`)
	// Anchor pattern
	return "^" + pattern + "$"
}

// PredicateFilter uses a custom predicate function
type PredicateFilter struct {
	predicate func(Event) bool
	name      string
}

// NewPredicateFilter creates a new predicate filter
func NewPredicateFilter(name string, predicate func(Event) bool) *PredicateFilter {
	return &PredicateFilter{
		predicate: predicate,
		name:      name,
	}
}

// Match applies the predicate
func (f *PredicateFilter) Match(event Event) bool {
	if f.predicate == nil {
		return true
	}
	return f.predicate(event)
}

// Transform returns the event unchanged
func (f *PredicateFilter) Transform(event Event) Event {
	return event
}

// String returns the string representation
func (f *PredicateFilter) String() string {
	return fmt.Sprintf("PredicateFilter(%s)", f.name)
}

// TypeFilter matches events by type
type TypeFilter struct {
	types map[EventType]bool
}

// NewTypeFilter creates a filter for specific event types
func NewTypeFilter(types ...EventType) *TypeFilter {
	typeMap := make(map[EventType]bool)
	for _, t := range types {
		typeMap[t] = true
	}
	return &TypeFilter{
		types: typeMap,
	}
}

// Match checks if event type is allowed
func (f *TypeFilter) Match(event Event) bool {
	return f.types[event.GetType()]
}

// Transform returns the event unchanged
func (f *TypeFilter) Transform(event Event) Event {
	return event
}

// String returns the string representation
func (f *TypeFilter) String() string {
	var types []string
	for t := range f.types {
		types = append(types, string(t))
	}
	return fmt.Sprintf("TypeFilter(%s)", strings.Join(types, ","))
}

// SourceFilter matches events from specific sources
type SourceFilter struct {
	sources   map[string]bool
	useRegex  bool
	sourceRe  *regexp.Regexp
}

// NewSourceFilter creates a filter for specific sources
func NewSourceFilter(sources ...string) *SourceFilter {
	sourceMap := make(map[string]bool)
	for _, s := range sources {
		sourceMap[s] = true
	}
	return &SourceFilter{
		sources: sourceMap,
	}
}

// NewSourceRegexFilter creates a regex-based source filter
func NewSourceRegexFilter(pattern string) (*SourceFilter, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid regex pattern: %w", err)
	}
	return &SourceFilter{
		useRegex: true,
		sourceRe: re,
	}, nil
}

// Match checks if event source matches
func (f *SourceFilter) Match(event Event) bool {
	if f.useRegex {
		return f.sourceRe.MatchString(event.GetSource())
	}
	return f.sources[event.GetSource()]
}

// Transform returns the event unchanged
func (f *SourceFilter) Transform(event Event) Event {
	return event
}

// String returns the string representation
func (f *SourceFilter) String() string {
	if f.useRegex {
		return fmt.Sprintf("SourceFilter(regex:%s)", f.sourceRe.String())
	}
	var sources []string
	for s := range f.sources {
		sources = append(sources, s)
	}
	return fmt.Sprintf("SourceFilter(%s)", strings.Join(sources, ","))
}

// MetadataFilter matches based on metadata
type MetadataFilter struct {
	key      string
	value    interface{}
	operator string // eq, ne, gt, lt, contains, regex
	regex    *regexp.Regexp
}

// NewMetadataFilter creates a metadata filter
func NewMetadataFilter(key string, operator string, value interface{}) (*MetadataFilter, error) {
	filter := &MetadataFilter{
		key:      key,
		value:    value,
		operator: operator,
	}

	if operator == "regex" {
		if pattern, ok := value.(string); ok {
			re, err := regexp.Compile(pattern)
			if err != nil {
				return nil, fmt.Errorf("invalid regex pattern: %w", err)
			}
			filter.regex = re
		} else {
			return nil, fmt.Errorf("regex operator requires string value")
		}
	}

	return filter, nil
}

// Match checks metadata conditions
func (f *MetadataFilter) Match(event Event) bool {
	metadata := event.GetMetadata()
	if metadata == nil {
		return false
	}

	val, exists := metadata[f.key]
	if !exists {
		return false
	}

	switch f.operator {
	case "eq":
		return val == f.value
	case "ne":
		return val != f.value
	case "contains":
		if str, ok := val.(string); ok {
			if pattern, ok := f.value.(string); ok {
				return strings.Contains(str, pattern)
			}
		}
		return false
	case "regex":
		if str, ok := val.(string); ok {
			return f.regex.MatchString(str)
		}
		return false
	default:
		// For numeric comparisons
		return compareValues(f.operator, val, f.value)
	}
}

// Transform returns the event unchanged
func (f *MetadataFilter) Transform(event Event) Event {
	return event
}

// String returns the string representation
func (f *MetadataFilter) String() string {
	return fmt.Sprintf("MetadataFilter(%s %s %v)", f.key, f.operator, f.value)
}

// compareValues performs numeric comparisons
func compareValues(operator string, a, b interface{}) bool {
	// Convert to float64 for comparison
	aFloat, aOk := toFloat64(a)
	bFloat, bOk := toFloat64(b)

	if !aOk || !bOk {
		return false
	}

	switch operator {
	case "gt":
		return aFloat > bFloat
	case "gte":
		return aFloat >= bFloat
	case "lt":
		return aFloat < bFloat
	case "lte":
		return aFloat <= bFloat
	default:
		return false
	}
}

// toFloat64 converts various numeric types to float64
func toFloat64(val interface{}) (float64, bool) {
	switch v := val.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	default:
		return 0, false
	}
}

// CompositeFilter combines multiple filters
type CompositeFilter struct {
	filters  []EventFilter
	operator string // "and" or "or"
}

// NewCompositeFilter creates a composite filter with AND logic
func NewCompositeFilter(filters ...EventFilter) *CompositeFilter {
	return &CompositeFilter{
		filters:  filters,
		operator: "and",
	}
}

// NewOrFilter creates a composite filter with OR logic
func NewOrFilter(filters ...EventFilter) *CompositeFilter {
	return &CompositeFilter{
		filters:  filters,
		operator: "or",
	}
}

// Match applies all filters based on operator
func (f *CompositeFilter) Match(event Event) bool {
	if len(f.filters) == 0 {
		return true
	}

	if f.operator == "or" {
		// OR logic: at least one must match
		for _, filter := range f.filters {
			if filter.Match(event) {
				return true
			}
		}
		return false
	}

	// AND logic: all must match
	for _, filter := range f.filters {
		if !filter.Match(event) {
			return false
		}
	}
	return true
}

// Transform applies transformations in sequence
func (f *CompositeFilter) Transform(event Event) Event {
	result := event
	for _, filter := range f.filters {
		result = filter.Transform(result)
	}
	return result
}

// String returns the string representation
func (f *CompositeFilter) String() string {
	var parts []string
	for _, filter := range f.filters {
		parts = append(parts, filter.String())
	}
	return fmt.Sprintf("CompositeFilter(%s: %s)",
		strings.ToUpper(f.operator),
		strings.Join(parts, ", "))
}

// RateLimitFilter limits event processing rate
type RateLimitFilter struct {
	ratePerSecond int
	tokens        chan struct{}
	stop          chan struct{}
}

// NewRateLimitFilter creates a rate limiting filter
func NewRateLimitFilter(ratePerSecond int) *RateLimitFilter {
	filter := &RateLimitFilter{
		ratePerSecond: ratePerSecond,
		tokens:        make(chan struct{}, ratePerSecond),
		stop:          make(chan struct{}),
	}

	// Fill initial tokens
	for i := 0; i < ratePerSecond; i++ {
		filter.tokens <- struct{}{}
	}

	// Start token refill goroutine
	go filter.refillTokens()

	return filter
}

// refillTokens adds tokens at the specified rate
func (f *RateLimitFilter) refillTokens() {
	ticker := time.NewTicker(time.Second / time.Duration(f.ratePerSecond))
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			select {
			case f.tokens <- struct{}{}:
				// Token added
			default:
				// Bucket full
			}
		case <-f.stop:
			return
		}
	}
}

// Match allows events if tokens are available
func (f *RateLimitFilter) Match(event Event) bool {
	select {
	case <-f.tokens:
		return true
	default:
		return false
	}
}

// Transform returns the event unchanged
func (f *RateLimitFilter) Transform(event Event) Event {
	return event
}

// String returns the string representation
func (f *RateLimitFilter) String() string {
	return fmt.Sprintf("RateLimitFilter(%d/s)", f.ratePerSecond)
}

// Stop stops the rate limiter
func (f *RateLimitFilter) Stop() {
	close(f.stop)
}

// TransformFilter modifies events
type TransformFilter struct {
	name      string
	transform func(Event) Event
}

// NewTransformFilter creates a transform filter
func NewTransformFilter(name string, transform func(Event) Event) *TransformFilter {
	return &TransformFilter{
		name:      name,
		transform: transform,
	}
}

// Match always returns true (transform-only filter)
func (f *TransformFilter) Match(event Event) bool {
	return true
}

// Transform applies the transformation
func (f *TransformFilter) Transform(event Event) Event {
	if f.transform == nil {
		return event
	}
	return f.transform(event)
}

// String returns the string representation
func (f *TransformFilter) String() string {
	return fmt.Sprintf("TransformFilter(%s)", f.name)
}

// PriorityFilter filters based on priority range
type PriorityFilter struct {
	min EventPriority
	max EventPriority
}

// NewPriorityFilter creates a priority range filter
func NewPriorityFilter(min, max EventPriority) *PriorityFilter {
	return &PriorityFilter{
		min: min,
		max: max,
	}
}

// Match checks if event priority is in range
func (f *PriorityFilter) Match(event Event) bool {
	// Check if event has priority metadata
	metadata := event.GetMetadata()
	if metadata == nil {
		return false
	}

	priority, ok := metadata["priority"].(EventPriority)
	if !ok {
		// Try int conversion
		if p, ok := metadata["priority"].(int); ok {
			priority = EventPriority(p)
		} else {
			return false
		}
	}

	return priority >= f.min && priority <= f.max
}

// Transform returns the event unchanged
func (f *PriorityFilter) Transform(event Event) Event {
	return event
}

// String returns the string representation
func (f *PriorityFilter) String() string {
	return fmt.Sprintf("PriorityFilter(%d-%d)", f.min, f.max)
}