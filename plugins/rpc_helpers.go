package plugins

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// serializeInput converts an input interface to bytes
func serializeInput(input interface{}) ([]byte, error) {
	if input == nil {
		return []byte{}, nil
	}

	// Check if input is already bytes
	if bytes, ok := input.([]byte); ok {
		return bytes, nil
	}

	// Otherwise, use JSON serialization
	return json.Marshal(input)
}

// deserializeOutput converts bytes to an output interface
func deserializeOutput(data []byte) (interface{}, error) {
	if len(data) == 0 {
		return nil, nil
	}

	// Try to unmarshal as JSON
	var result interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		// If JSON fails, return raw bytes
		return data, nil
	}

	return result, nil
}

// extractMetadata extracts metadata from context
func extractMetadata(ctx context.Context) map[string]string {
	metadata := make(map[string]string)

	// Add timestamp
	metadata["timestamp"] = time.Now().Format(time.RFC3339)

	// Extract any context values (this would be extended based on actual needs)
	if deadline, ok := ctx.Deadline(); ok {
		metadata["deadline"] = deadline.Format(time.RFC3339)
	}

	return metadata
}

// RPCRetryPolicy defines retry behavior for RPC calls
type RPCRetryPolicy struct {
	MaxAttempts       int
	InitialBackoff    time.Duration
	MaxBackoff        time.Duration
	BackoffMultiplier float64
}

// DefaultRPCRetryPolicy returns a default retry policy
func DefaultRPCRetryPolicy() *RPCRetryPolicy {
	return &RPCRetryPolicy{
		MaxAttempts:       3,
		InitialBackoff:    100 * time.Millisecond,
		MaxBackoff:        10 * time.Second,
		BackoffMultiplier: 2.0,
	}
}

// withRetry executes a function with retry logic
func withRetry(ctx context.Context, policy *RPCRetryPolicy, fn func() error) error {
	if policy == nil {
		policy = DefaultRPCRetryPolicy()
	}

	var lastErr error
	backoff := policy.InitialBackoff

	for attempt := 1; attempt <= policy.MaxAttempts; attempt++ {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Try the operation
		if err := fn(); err == nil {
			return nil
		} else {
			lastErr = err

			// Don't retry on the last attempt
			if attempt == policy.MaxAttempts {
				break
			}

			// Calculate next backoff
			if backoff < policy.MaxBackoff {
				backoff = time.Duration(float64(backoff) * policy.BackoffMultiplier)
				if backoff > policy.MaxBackoff {
					backoff = policy.MaxBackoff
				}
			}

			// Wait before retry
			select {
			case <-time.After(backoff):
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}

	return fmt.Errorf("operation failed after %d attempts: %w", policy.MaxAttempts, lastErr)
}

// RPCTimeout provides timeout configuration for RPC operations
type RPCTimeout struct {
	Connect     time.Duration
	Execute     time.Duration
	HealthCheck time.Duration
	Cleanup     time.Duration
}

// DefaultRPCTimeout returns default timeout values
func DefaultRPCTimeout() *RPCTimeout {
	return &RPCTimeout{
		Connect:     10 * time.Second,
		Execute:     60 * time.Second,
		HealthCheck: 10 * time.Second,
		Cleanup:     30 * time.Second,
	}
}

// RPCMetrics tracks RPC operation metrics
type RPCMetrics struct {
	TotalCalls      int64
	SuccessfulCalls int64
	FailedCalls     int64
	TotalDuration   time.Duration
	LastCallTime    time.Time
	LastError       error
}

// Record records a metric for an RPC call
func (m *RPCMetrics) Record(success bool, duration time.Duration, err error) {
	m.TotalCalls++
	if success {
		m.SuccessfulCalls++
	} else {
		m.FailedCalls++
		m.LastError = err
	}
	m.TotalDuration += duration
	m.LastCallTime = time.Now()
}

// SuccessRate returns the success rate percentage
func (m *RPCMetrics) SuccessRate() float64 {
	if m.TotalCalls == 0 {
		return 0
	}
	return float64(m.SuccessfulCalls) / float64(m.TotalCalls) * 100
}

// AverageDuration returns the average call duration
func (m *RPCMetrics) AverageDuration() time.Duration {
	if m.TotalCalls == 0 {
		return 0
	}
	return time.Duration(int64(m.TotalDuration) / m.TotalCalls)
}
