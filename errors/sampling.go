package errors

import (
	"sync"
	"time"
)

// ErrorSampler implements rate-limited error logging to prevent log flooding.
//
// When the same error occurs repeatedly at high volume, the sampler logs only
// a subset of occurrences based on configured sampling strategy. This prevents
// overwhelming the logging system while still capturing error trends.
//
// Thread-safe: Multiple goroutines can safely call ShouldLog concurrently.
//
// Example:
//
//	sampler := NewErrorSampler(SamplingConfig{
//	    Strategy: StrategyRateLimited,
//	    MaxPerSecond: 10,
//	})
//
//	if sampler.ShouldLog("database_connection_failed") {
//	    logger.Error("database connection failed", "error", err)
//	}
type ErrorSampler struct {
	mu       sync.RWMutex
	config   SamplingConfig
	counters map[string]*errorCounter
}

// SamplingStrategy defines how errors are sampled.
type SamplingStrategy string

const (
	// StrategyNone logs all errors (no sampling)
	StrategyNone SamplingStrategy = "none"

	// StrategyRateLimited limits error logs to N per second
	StrategyRateLimited SamplingStrategy = "rate_limited"

	// StrategyFirstN logs only the first N occurrences, then drops
	StrategyFirstN SamplingStrategy = "first_n"

	// StrategyEveryNth logs every Nth occurrence (e.g., 1 in 100)
	StrategyEveryNth SamplingStrategy = "every_nth"

	// StrategyAdaptive adjusts sampling rate based on error frequency
	StrategyAdaptive SamplingStrategy = "adaptive"
)

// SamplingConfig configures error sampling behavior.
type SamplingConfig struct {
	// Strategy determines how errors are sampled
	Strategy SamplingStrategy

	// MaxPerSecond limits error logs to this many per second (for StrategyRateLimited)
	MaxPerSecond int

	// FirstN logs only first N occurrences (for StrategyFirstN)
	FirstN int

	// EveryNth logs every Nth occurrence (for StrategyEveryNth, e.g., 100 = 1%)
	EveryNth int

	// WindowSize for adaptive sampling (default: 1 minute)
	WindowSize time.Duration

	// MinSampleRate minimum sampling rate for adaptive strategy (0.0 to 1.0)
	MinSampleRate float64

	// MaxSampleRate maximum sampling rate for adaptive strategy (0.0 to 1.0)
	MaxSampleRate float64
}

// DefaultSamplingConfig returns default sampling configuration.
//
// Default: Rate-limited to 10 errors per second per error key.
func DefaultSamplingConfig() SamplingConfig {
	return SamplingConfig{
		Strategy:      StrategyRateLimited,
		MaxPerSecond:  10,
		FirstN:        100,
		EveryNth:      100,
		WindowSize:    time.Minute,
		MinSampleRate: 0.01, // 1%
		MaxSampleRate: 1.0,  // 100%
	}
}

// errorCounter tracks error occurrences for sampling.
type errorCounter struct {
	mu          sync.Mutex
	count       int64     // Total occurrences
	lastLog     time.Time // Last time this error was logged
	windowStart time.Time // Start of current window
	windowCount int64     // Count in current window
	currentRate float64   // Current sampling rate (for adaptive)
}

// NewErrorSampler creates a new ErrorSampler with the given configuration.
//
// Example:
//
//	sampler := NewErrorSampler(SamplingConfig{
//	    Strategy: StrategyRateLimited,
//	    MaxPerSecond: 10,
//	})
func NewErrorSampler(config SamplingConfig) *ErrorSampler {
	// Apply defaults for missing values
	if config.WindowSize == 0 {
		config.WindowSize = time.Minute
	}
	if config.MinSampleRate == 0 {
		config.MinSampleRate = 0.01
	}
	if config.MaxSampleRate == 0 {
		config.MaxSampleRate = 1.0
	}

	return &ErrorSampler{
		config:   config,
		counters: make(map[string]*errorCounter),
	}
}

// ShouldLog determines whether an error should be logged based on sampling strategy.
//
// Parameters:
//   - errorKey: Unique identifier for the error (e.g., error code, error message hash)
//
// Returns:
//   - true if the error should be logged, false if it should be sampled out
//
// Thread-safe: Can be called concurrently from multiple goroutines.
//
// Example:
//
//	if sampler.ShouldLog("ERR_DATABASE_UNAVAILABLE") {
//	    logger.Error("database unavailable", "error", err)
//	}
func (s *ErrorSampler) ShouldLog(errorKey string) bool {
	// Get or create counter for this error
	counter := s.getOrCreateCounter(errorKey)

	counter.mu.Lock()
	defer counter.mu.Unlock()

	// Increment occurrence count
	counter.count++
	now := time.Now()

	// Strategy: None - log everything but still track
	if s.config.Strategy == StrategyNone {
		counter.lastLog = now
		return true
	}

	switch s.config.Strategy {
	case StrategyRateLimited:
		return s.shouldLogRateLimited(counter, now)

	case StrategyFirstN:
		return s.shouldLogFirstN(counter)

	case StrategyEveryNth:
		return s.shouldLogEveryNth(counter)

	case StrategyAdaptive:
		return s.shouldLogAdaptive(counter, now)

	default:
		counter.lastLog = now
		return true
	}
}

// GetStats returns statistics for a specific error key.
//
// Returns total occurrences and last log time.
//
// Example:
//
//	count, lastLog := sampler.GetStats("ERR_DATABASE_UNAVAILABLE")
//	logger.Info("error stats", "total_count", count, "last_log", lastLog)
func (s *ErrorSampler) GetStats(errorKey string) (count int64, lastLog time.Time) {
	s.mu.RLock()
	counter, exists := s.counters[errorKey]
	s.mu.RUnlock()

	if !exists {
		return 0, time.Time{}
	}

	counter.mu.Lock()
	defer counter.mu.Unlock()

	return counter.count, counter.lastLog
}

// Reset clears all sampling counters.
//
// Useful for testing or when you want to reset sampling state.
func (s *ErrorSampler) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counters = make(map[string]*errorCounter)
}

// getOrCreateCounter returns the counter for an error key, creating it if needed.
func (s *ErrorSampler) getOrCreateCounter(errorKey string) *errorCounter {
	s.mu.RLock()
	counter, exists := s.counters[errorKey]
	s.mu.RUnlock()

	if exists {
		return counter
	}

	// Create new counter
	s.mu.Lock()
	defer s.mu.Unlock()

	// Double-check after acquiring write lock
	if counter, exists = s.counters[errorKey]; exists {
		return counter
	}

	counter = &errorCounter{
		currentRate: s.config.MaxSampleRate, // Start at max rate
		windowStart: time.Now(),
	}
	s.counters[errorKey] = counter

	return counter
}

// shouldLogRateLimited implements rate-limited sampling.
//
// Logs up to MaxPerSecond errors per second.
func (s *ErrorSampler) shouldLogRateLimited(counter *errorCounter, now time.Time) bool {
	// Allow if it's been more than 1 second / MaxPerSecond since last log
	minInterval := time.Second / time.Duration(s.config.MaxPerSecond)

	if now.Sub(counter.lastLog) >= minInterval {
		counter.lastLog = now
		return true
	}

	return false
}

// shouldLogFirstN implements first-N sampling.
//
// Logs only the first N occurrences, then suppresses all subsequent logs.
func (s *ErrorSampler) shouldLogFirstN(counter *errorCounter) bool {
	if counter.count <= int64(s.config.FirstN) {
		counter.lastLog = time.Now()
		return true
	}
	return false
}

// shouldLogEveryNth implements every-Nth sampling.
//
// Logs every Nth occurrence (e.g., EveryNth=100 means 1% sampling).
func (s *ErrorSampler) shouldLogEveryNth(counter *errorCounter) bool {
	if counter.count%int64(s.config.EveryNth) == 0 {
		counter.lastLog = time.Now()
		return true
	}
	return false
}

// shouldLogAdaptive implements adaptive sampling.
//
// Adjusts sampling rate based on error frequency:
//   - Low frequency errors: sample at MaxSampleRate (log most/all)
//   - High frequency errors: reduce to MinSampleRate (log fewer)
func (s *ErrorSampler) shouldLogAdaptive(counter *errorCounter, now time.Time) bool {
	// Check if we've crossed into a new window
	if now.Sub(counter.windowStart) >= s.config.WindowSize {
		// Calculate error rate for the previous window
		errorsPerSecond := float64(counter.windowCount) / s.config.WindowSize.Seconds()

		// Adjust sampling rate based on error frequency
		// High error rate = lower sampling rate
		if errorsPerSecond > 100 {
			// Very high frequency - use minimum sample rate
			counter.currentRate = s.config.MinSampleRate
		} else if errorsPerSecond > 10 {
			// Medium frequency - scale between min and max
			counter.currentRate = s.config.MinSampleRate +
				(s.config.MaxSampleRate-s.config.MinSampleRate)*0.5
		} else {
			// Low frequency - use maximum sample rate
			counter.currentRate = s.config.MaxSampleRate
		}

		// Reset window
		counter.windowStart = now
		counter.windowCount = 0
	}

	counter.windowCount++

	// Sample based on current rate
	// Use modulo for deterministic sampling
	if counter.currentRate <= 0 {
		// Avoid division by zero or negative rates; do not log
		return false
	}

	threshold := int64(1.0 / counter.currentRate)
	if counter.count%threshold == 0 {
		counter.lastLog = now
		return true
	}

	return false
}
