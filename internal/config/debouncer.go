// Package config provides configuration loading and validation for GoMeta.
package config

import (
	"sync"
	"time"
)

// debouncer delays function execution until a quiet period occurs.
// This prevents reload storms when files are rapidly modified (e.g., during saves).
//
// The debouncer ensures that if Trigger() is called repeatedly within the
// debounce duration, the function executes only once after the last trigger.
type debouncer struct {
	duration time.Duration
	timer    *time.Timer
	mu       sync.Mutex
	stopped  bool
}

// newDebouncer creates a debouncer with the specified quiet period.
//
// The duration parameter determines how long to wait after the last Trigger()
// call before executing the function.
//
// Example:
//
//	d := newDebouncer(300 * time.Millisecond)
//	defer d.Stop()
//	d.Trigger(func() { fmt.Println("Executed!") })
func newDebouncer(duration time.Duration) *debouncer {
	return &debouncer{
		duration: duration,
	}
}

// Trigger schedules fn to execute after the quiet period.
// Repeated calls reset the timer, ensuring fn executes only once
// after the last Trigger() call.
//
// If Stop() has been called, Trigger() is a no-op.
//
// Example:
//
//	d.Trigger(func() { reloadConfig() })
//	d.Trigger(func() { reloadConfig() }) // First trigger cancelled
//	// After 300ms quiet period, reloadConfig() executes once
func (d *debouncer) Trigger(fn func()) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.stopped {
		return
	}

	// Stop existing timer if running
	if d.timer != nil {
		d.timer.Stop()
	}

	// Start new timer
	d.timer = time.AfterFunc(d.duration, fn)
}

// Stop prevents future executions and stops any pending timer.
// After Stop() is called, subsequent Trigger() calls are ignored.
//
// Stop() is idempotent and safe to call multiple times.
//
// Example:
//
//	d := newDebouncer(300 * time.Millisecond)
//	d.Trigger(func() { fmt.Println("Won't execute") })
//	d.Stop() // Cancels pending execution
func (d *debouncer) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.stopped = true
	if d.timer != nil {
		d.timer.Stop()
	}
}
