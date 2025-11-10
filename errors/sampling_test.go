package errors

import (
	"testing"
	"time"
)

func TestNewErrorSampler(t *testing.T) {
	config := SamplingConfig{
		Strategy:     StrategyRateLimited,
		MaxPerSecond: 5,
	}

	sampler := NewErrorSampler(config)

	if sampler == nil {
		t.Fatal("NewErrorSampler returned nil")
	}

	if sampler.config.Strategy != StrategyRateLimited {
		t.Errorf("expected strategy %v, got %v", StrategyRateLimited, sampler.config.Strategy)
	}

	if sampler.counters == nil {
		t.Error("counters map not initialized")
	}
}

func TestDefaultSamplingConfig(t *testing.T) {
	config := DefaultSamplingConfig()

	if config.Strategy != StrategyRateLimited {
		t.Errorf("expected default strategy %v, got %v", StrategyRateLimited, config.Strategy)
	}

	if config.MaxPerSecond != 10 {
		t.Errorf("expected MaxPerSecond 10, got %d", config.MaxPerSecond)
	}

	if config.WindowSize != time.Minute {
		t.Errorf("expected WindowSize 1 minute, got %v", config.WindowSize)
	}

	if config.MinSampleRate != 0.01 {
		t.Errorf("expected MinSampleRate 0.01, got %f", config.MinSampleRate)
	}

	if config.MaxSampleRate != 1.0 {
		t.Errorf("expected MaxSampleRate 1.0, got %f", config.MaxSampleRate)
	}
}

func TestSamplingStrategyNone(t *testing.T) {
	sampler := NewErrorSampler(SamplingConfig{
		Strategy: StrategyNone,
	})

	// All errors should be logged
	for i := 0; i < 1000; i++ {
		if !sampler.ShouldLog("test_error") {
			t.Errorf("iteration %d: expected ShouldLog to return true with StrategyNone", i)
		}
	}
}

func TestSamplingStrategyRateLimited(t *testing.T) {
	sampler := NewErrorSampler(SamplingConfig{
		Strategy:     StrategyRateLimited,
		MaxPerSecond: 10, // 10 per second = 100ms between logs
	})

	errorKey := "rate_limited_error"

	// First call should be logged
	if !sampler.ShouldLog(errorKey) {
		t.Error("first occurrence should be logged")
	}

	// Immediate second call should be suppressed
	if sampler.ShouldLog(errorKey) {
		t.Error("immediate second call should be suppressed")
	}

	// Wait for rate limit to reset (100ms)
	time.Sleep(150 * time.Millisecond)

	// Should be logged again
	if !sampler.ShouldLog(errorKey) {
		t.Error("call after rate limit reset should be logged")
	}
}

func TestSamplingStrategyFirstN(t *testing.T) {
	sampler := NewErrorSampler(SamplingConfig{
		Strategy: StrategyFirstN,
		FirstN:   5,
	})

	errorKey := "first_n_error"
	loggedCount := 0

	// First 5 should be logged
	for i := 0; i < 10; i++ {
		if sampler.ShouldLog(errorKey) {
			loggedCount++
		}
	}

	if loggedCount != 5 {
		t.Errorf("expected 5 logs, got %d", loggedCount)
	}

	// Verify counter is tracking correctly
	count, _ := sampler.GetStats(errorKey)
	if count != 10 {
		t.Errorf("expected count 10, got %d", count)
	}
}

func TestSamplingStrategyEveryNth(t *testing.T) {
	sampler := NewErrorSampler(SamplingConfig{
		Strategy: StrategyEveryNth,
		EveryNth: 10, // Log every 10th occurrence
	})

	errorKey := "every_nth_error"
	loggedCount := 0

	// Generate 100 occurrences
	for i := 0; i < 100; i++ {
		if sampler.ShouldLog(errorKey) {
			loggedCount++
		}
	}

	// Should log 10 times (every 10th)
	if loggedCount != 10 {
		t.Errorf("expected 10 logs, got %d", loggedCount)
	}
}

func TestSamplingStrategyAdaptive(t *testing.T) {
	sampler := NewErrorSampler(SamplingConfig{
		Strategy:      StrategyAdaptive,
		WindowSize:    50 * time.Millisecond, // Short window for testing
		MinSampleRate: 0.1,                   // 10%
		MaxSampleRate: 1.0,                   // 100%
	})

	errorKey := "adaptive_error"

	// Phase 1: Generate high-frequency errors in first window
	// This establishes the error rate so the sampler adapts
	for i := 0; i < 100; i++ {
		sampler.ShouldLog(errorKey)
		// No sleep - high frequency
	}

	// Wait for window to complete and rate to adjust
	time.Sleep(60 * time.Millisecond)

	// Phase 2: Generate more high-frequency errors
	// Now the sampler should have adapted to lower sampling rate
	adaptedLogged := 0
	for i := 0; i < 100; i++ {
		if sampler.ShouldLog(errorKey) {
			adaptedLogged++
		}
		// No sleep - high frequency
	}

	// After adaptation, should log fewer (reduced sampling rate)
	// With MinSampleRate of 0.1, we expect around 10% = 10 logs
	// Allow for some variance
	if adaptedLogged > 30 {
		t.Errorf("expected fewer logs after adaptation (around 10-20), got %d", adaptedLogged)
	}

	if adaptedLogged < 5 {
		t.Errorf("expected at least some logs after adaptation, got %d", adaptedLogged)
	}
}

func TestGetStats(t *testing.T) {
	sampler := NewErrorSampler(SamplingConfig{
		Strategy: StrategyNone,
	})

	errorKey := "stats_error"

	// No occurrences yet
	count, lastLog := sampler.GetStats(errorKey)
	if count != 0 {
		t.Errorf("expected count 0, got %d", count)
	}
	if !lastLog.IsZero() {
		t.Errorf("expected zero time for lastLog, got %v", lastLog)
	}

	// Generate some errors
	beforeTime := time.Now()
	for i := 0; i < 5; i++ {
		sampler.ShouldLog(errorKey)
	}
	afterTime := time.Now()

	// Check stats
	count, lastLog = sampler.GetStats(errorKey)
	if count != 5 {
		t.Errorf("expected count 5, got %d", count)
	}

	if lastLog.Before(beforeTime) || lastLog.After(afterTime) {
		t.Errorf("lastLog %v not within expected range [%v, %v]", lastLog, beforeTime, afterTime)
	}
}

func TestReset(t *testing.T) {
	sampler := NewErrorSampler(SamplingConfig{
		Strategy: StrategyNone,
	})

	errorKey := "reset_error"

	// Generate some errors
	for i := 0; i < 10; i++ {
		sampler.ShouldLog(errorKey)
	}

	// Verify stats before reset
	count, _ := sampler.GetStats(errorKey)
	if count != 10 {
		t.Errorf("expected count 10 before reset, got %d", count)
	}

	// Reset
	sampler.Reset()

	// Verify stats after reset
	count, lastLog := sampler.GetStats(errorKey)
	if count != 0 {
		t.Errorf("expected count 0 after reset, got %d", count)
	}
	if !lastLog.IsZero() {
		t.Errorf("expected zero time after reset, got %v", lastLog)
	}
}

func TestMultipleErrorKeys(t *testing.T) {
	sampler := NewErrorSampler(SamplingConfig{
		Strategy: StrategyFirstN,
		FirstN:   3,
	})

	// Generate errors for multiple keys
	for i := 0; i < 5; i++ {
		sampler.ShouldLog("error_a")
		sampler.ShouldLog("error_b")
		sampler.ShouldLog("error_c")
	}

	// Each key should have logged 3 times
	for _, key := range []string{"error_a", "error_b", "error_c"} {
		count, _ := sampler.GetStats(key)
		if count != 5 {
			t.Errorf("key %s: expected count 5, got %d", key, count)
		}
	}
}

func TestConcurrentAccess(t *testing.T) {
	sampler := NewErrorSampler(SamplingConfig{
		Strategy: StrategyNone,
	})

	errorKey := "concurrent_error"
	iterations := 100

	// Launch multiple goroutines
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < iterations; j++ {
				sampler.ShouldLog(errorKey)
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify total count
	count, _ := sampler.GetStats(errorKey)
	expected := int64(10 * iterations)
	if count != expected {
		t.Errorf("expected count %d, got %d", expected, count)
	}
}

func TestRateLimitedPrecision(t *testing.T) {
	sampler := NewErrorSampler(SamplingConfig{
		Strategy:     StrategyRateLimited,
		MaxPerSecond: 50, // 50 per second = 20ms between logs
	})

	errorKey := "precision_error"
	loggedCount := 0

	// Generate errors over 1 second
	// Should log approximately 50 (50 per second * 1 second)
	start := time.Now()
	for time.Since(start) < 1*time.Second {
		if sampler.ShouldLog(errorKey) {
			loggedCount++
		}
		time.Sleep(15 * time.Millisecond) // Slightly faster than rate limit
	}

	// Allow for generous variance (±40%) to account for timing variations
	expectedMin := 30 // 50 * 0.6
	expectedMax := 70 // 50 * 1.4

	if loggedCount < expectedMin || loggedCount > expectedMax {
		t.Errorf("expected logged count between %d and %d, got %d",
			expectedMin, expectedMax, loggedCount)
	}
}

func TestDefaultValuesApplied(t *testing.T) {
	// Create config with missing values
	sampler := NewErrorSampler(SamplingConfig{
		Strategy: StrategyAdaptive,
		// Omit WindowSize, MinSampleRate, MaxSampleRate
	})

	// Defaults should be applied
	if sampler.config.WindowSize != time.Minute {
		t.Errorf("expected default WindowSize 1 minute, got %v", sampler.config.WindowSize)
	}

	if sampler.config.MinSampleRate != 0.01 {
		t.Errorf("expected default MinSampleRate 0.01, got %f", sampler.config.MinSampleRate)
	}

	if sampler.config.MaxSampleRate != 1.0 {
		t.Errorf("expected default MaxSampleRate 1.0, got %f", sampler.config.MaxSampleRate)
	}
}
