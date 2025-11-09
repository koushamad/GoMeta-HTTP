package config

import (
	"sync/atomic"
	"testing"
	"time"
)

// TestDebouncer_SingleTrigger verifies single trigger executes function
func TestDebouncer_SingleTrigger(t *testing.T) {
	var executed atomic.Bool
	fn := func() {
		executed.Store(true)
	}

	d := newDebouncer(100 * time.Millisecond)
	defer d.Stop()

	d.Trigger(fn)

	// Wait for execution
	time.Sleep(200 * time.Millisecond)

	if !executed.Load() {
		t.Error("Function was not executed")
	}
}

// TestDebouncer_RapidTriggers verifies debouncing collapses rapid triggers
func TestDebouncer_RapidTriggers(t *testing.T) {
	var execCount atomic.Int32
	fn := func() {
		execCount.Add(1)
	}

	d := newDebouncer(200 * time.Millisecond)
	defer d.Stop()

	// Trigger 10 times rapidly
	for i := 0; i < 10; i++ {
		d.Trigger(fn)
		time.Sleep(10 * time.Millisecond)
	}

	// Wait for debounce + execution
	time.Sleep(400 * time.Millisecond)

	// Should execute only once (debounced)
	count := execCount.Load()
	if count != 1 {
		t.Errorf("Expected 1 execution, got %d", count)
	}
}

// TestDebouncer_Stop verifies Stop() prevents execution
func TestDebouncer_Stop(t *testing.T) {
	var executed atomic.Bool
	fn := func() {
		executed.Store(true)
	}

	d := newDebouncer(100 * time.Millisecond)

	d.Trigger(fn)
	d.Stop() // Stop immediately

	// Wait past debounce duration
	time.Sleep(200 * time.Millisecond)

	if executed.Load() {
		t.Error("Function executed despite Stop()")
	}
}

// TestDebouncer_StopMultipleCalls verifies Stop() is idempotent
func TestDebouncer_StopMultipleCalls(t *testing.T) {
	d := newDebouncer(100 * time.Millisecond)

	// Call Stop() multiple times (should not panic)
	d.Stop()
	d.Stop()
	d.Stop()

	// Should be safe to call
}

// TestDebouncer_TriggerAfterStop verifies Trigger() after Stop() is no-op
func TestDebouncer_TriggerAfterStop(t *testing.T) {
	var executed atomic.Bool
	fn := func() {
		executed.Store(true)
	}

	d := newDebouncer(100 * time.Millisecond)
	d.Stop()

	// Trigger after stop should be ignored
	d.Trigger(fn)

	time.Sleep(200 * time.Millisecond)

	if executed.Load() {
		t.Error("Function executed after Stop()")
	}
}
