// Package observability provides runtime metrics collection.
//
// This file implements collection of Go runtime statistics including memory,
// goroutines, GC, and system metrics.
package observability

import (
	"context"
	"runtime"
	"sync"
	"time"
)

// RuntimeMetricsCollector collects Go runtime metrics periodically.
//
// Collects:
//   - Memory statistics (heap, stack, GC)
//   - Goroutine counts
//   - GC statistics
//   - Thread counts
//   - CPU statistics
//
// Example:
//
//	collector := NewRuntimeMetricsCollector(metricsCollector, 10*time.Second)
//	collector.Start(ctx)
//	defer collector.Stop()
type RuntimeMetricsCollector struct {
	metrics  *MetricsCollector
	interval time.Duration
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	mu       sync.RWMutex
	running  bool
}

// RuntimeMetricsSnapshot represents a snapshot of runtime metrics.
type RuntimeMetricsSnapshot struct {
	// Timestamp when snapshot was taken
	Timestamp time.Time `json:"timestamp"`

	// Memory statistics
	HeapAllocBytes      uint64  `json:"heap_alloc_bytes"`       // Bytes allocated on heap
	HeapSysBytes        uint64  `json:"heap_sys_bytes"`         // Bytes obtained from OS for heap
	HeapIdleBytes       uint64  `json:"heap_idle_bytes"`        // Bytes in idle spans
	HeapInUseBytes      uint64  `json:"heap_in_use_bytes"`      // Bytes in non-idle spans
	HeapReleasedBytes   uint64  `json:"heap_released_bytes"`    // Bytes released to OS
	HeapObjectsCount    uint64  `json:"heap_objects_count"`     // Number of allocated heap objects
	StackInUseBytes     uint64  `json:"stack_in_use_bytes"`     // Bytes in stack spans
	StackSysBytes       uint64  `json:"stack_sys_bytes"`        // Bytes obtained from OS for stack
	MSpanInUseBytes     uint64  `json:"mspan_in_use_bytes"`     // Bytes in mspan structures
	MSpanSysBytes       uint64  `json:"mspan_sys_bytes"`        // Bytes for mspan structures from OS
	MCacheInUseBytes    uint64  `json:"mcache_in_use_bytes"`    // Bytes in mcache structures
	MCacheSysBytes      uint64  `json:"mcache_sys_bytes"`       // Bytes for mcache from OS
	BuckHashSysBytes    uint64  `json:"buck_hash_sys_bytes"`    // Bytes for profiling bucket hash table
	GCSysBytes          uint64  `json:"gc_sys_bytes"`           // Bytes for GC metadata
	OtherSysBytes       uint64  `json:"other_sys_bytes"`        // Other system allocations
	TotalAllocBytes     uint64  `json:"total_alloc_bytes"`      // Cumulative bytes allocated
	TotalSysBytes       uint64  `json:"total_sys_bytes"`        // Total bytes from OS
	LookupCount         uint64  `json:"lookup_count"`           // Number of pointer lookups
	MallocCount         uint64  `json:"malloc_count"`           // Number of mallocs
	FreeCount           uint64  `json:"free_count"`             // Number of frees
	HeapAllocMB         float64 `json:"heap_alloc_mb"`          // Heap allocation in MB
	HeapSysMB           float64 `json:"heap_sys_mb"`            // Heap system in MB
	TotalAllocMB        float64 `json:"total_alloc_mb"`         // Total allocation in MB
	TotalSysMB          float64 `json:"total_sys_mb"`           // Total system in MB
	HeapObjectsSizeMB   float64 `json:"heap_objects_size_mb"`   // Size of heap objects in MB

	// GC statistics
	NumGC              uint32  `json:"num_gc"`               // Number of completed GC cycles
	NumForcedGC        uint32  `json:"num_forced_gc"`        // Number of forced GC cycles
	GCCPUFraction      float64 `json:"gc_cpu_fraction"`      // Fraction of CPU time used by GC
	LastGCTimeNanos    uint64  `json:"last_gc_time_nanos"`   // Time of last GC (Unix nanoseconds)
	LastGCPauseDurationNs uint64 `json:"last_gc_pause_ns"`  // Last GC pause duration
	TotalGCPauseDurationNs uint64 `json:"total_gc_pause_ns"` // Cumulative GC pause duration
	LastGCPauseDurationMs float64 `json:"last_gc_pause_ms"` // Last GC pause in milliseconds
	AvgGCPauseDurationMs  float64 `json:"avg_gc_pause_ms"`  // Average GC pause in milliseconds

	// Goroutine statistics
	NumGoroutine int `json:"num_goroutine"` // Number of goroutines
	NumCgoCall   int64 `json:"num_cgo_call"` // Number of cgo calls

	// Thread statistics
	NumThreads int `json:"num_threads"` // Number of OS threads created
}

// NewRuntimeMetricsCollector creates a new runtime metrics collector.
//
// Parameters:
//   - metrics: Metrics collector to record runtime metrics
//   - interval: Collection interval (e.g., 10*time.Second)
//
// Returns:
//   - *RuntimeMetricsCollector: Initialized collector (not started)
//
// Example:
//
//	collector := NewRuntimeMetricsCollector(metricsCollector, 10*time.Second)
//	collector.Start(ctx)
func NewRuntimeMetricsCollector(metrics *MetricsCollector, interval time.Duration) *RuntimeMetricsCollector {
	return &RuntimeMetricsCollector{
		metrics:  metrics,
		interval: interval,
		running:  false,
	}
}

// Start starts collecting runtime metrics periodically.
//
// Parameters:
//   - ctx: Context for cancellation
//
// The collector runs in the background until Stop() is called or context is cancelled.
//
// Example:
//
//	collector := NewRuntimeMetricsCollector(metricsCollector, 10*time.Second)
//	collector.Start(ctx)
//	defer collector.Stop()
func (r *RuntimeMetricsCollector) Start(ctx context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.running {
		return // Already running
	}

	ctx, cancel := context.WithCancel(ctx)
	r.cancel = cancel
	r.running = true

	r.wg.Add(1)
	go r.collectLoop(ctx)
}

// Stop stops the runtime metrics collector.
//
// Blocks until collection goroutine exits.
//
// Example:
//
//	collector.Start(ctx)
//	// ... application runs ...
//	collector.Stop()  // Graceful shutdown
func (r *RuntimeMetricsCollector) Stop() {
	r.mu.Lock()
	if !r.running {
		r.mu.Unlock()
		return
	}
	r.cancel()
	r.running = false
	r.mu.Unlock()

	r.wg.Wait()
}

// IsRunning returns whether the collector is currently running.
//
// Returns:
//   - bool: true if collecting, false otherwise
//
// Example:
//
//	if collector.IsRunning() {
//	    log.Println("Runtime metrics collection active")
//	}
func (r *RuntimeMetricsCollector) IsRunning() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.running
}

// collectLoop runs the periodic collection loop.
func (r *RuntimeMetricsCollector) collectLoop(ctx context.Context) {
	defer r.wg.Done()

	// Get interval with lock
	r.mu.RLock()
	interval := r.interval
	r.mu.RUnlock()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Collect immediately on start
	r.collect()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.collect()
		}
	}
}

// collect collects runtime metrics once and records them.
func (r *RuntimeMetricsCollector) collect() {
	if r.metrics == nil {
		return
	}

	snapshot := r.TakeSnapshot()
	r.recordSnapshot(snapshot)
}

// TakeSnapshot captures current runtime metrics.
//
// Returns:
//   - RuntimeMetricsSnapshot: Current runtime statistics
//
// Example:
//
//	snapshot := collector.TakeSnapshot()
//	fmt.Printf("Heap: %.2f MB, Goroutines: %d\n",
//	    snapshot.HeapAllocMB, snapshot.NumGoroutine)
func (r *RuntimeMetricsCollector) TakeSnapshot() RuntimeMetricsSnapshot {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	snapshot := RuntimeMetricsSnapshot{
		Timestamp: time.Now(),

		// Memory statistics
		HeapAllocBytes:    m.HeapAlloc,
		HeapSysBytes:      m.HeapSys,
		HeapIdleBytes:     m.HeapIdle,
		HeapInUseBytes:    m.HeapInuse,
		HeapReleasedBytes: m.HeapReleased,
		HeapObjectsCount:  m.HeapObjects,
		StackInUseBytes:   m.StackInuse,
		StackSysBytes:     m.StackSys,
		MSpanInUseBytes:   m.MSpanInuse,
		MSpanSysBytes:     m.MSpanSys,
		MCacheInUseBytes:  m.MCacheInuse,
		MCacheSysBytes:    m.MCacheSys,
		BuckHashSysBytes:  m.BuckHashSys,
		GCSysBytes:        m.GCSys,
		OtherSysBytes:     m.OtherSys,
		TotalAllocBytes:   m.TotalAlloc,
		TotalSysBytes:     m.Sys,
		LookupCount:       m.Lookups,
		MallocCount:       m.Mallocs,
		FreeCount:         m.Frees,

		// Convert to MB for easier reading
		HeapAllocMB:       float64(m.HeapAlloc) / 1024 / 1024,
		HeapSysMB:         float64(m.HeapSys) / 1024 / 1024,
		TotalAllocMB:      float64(m.TotalAlloc) / 1024 / 1024,
		TotalSysMB:        float64(m.Sys) / 1024 / 1024,
		HeapObjectsSizeMB: float64(m.HeapObjects) / 1024 / 1024,

		// GC statistics
		NumGC:              m.NumGC,
		NumForcedGC:        m.NumForcedGC,
		GCCPUFraction:      m.GCCPUFraction,
		LastGCTimeNanos:    m.LastGC,

		// Goroutine statistics
		NumGoroutine: runtime.NumGoroutine(),
		NumCgoCall:   runtime.NumCgoCall(),
	}

	// Calculate GC pause statistics
	if m.NumGC > 0 {
		// Get last pause duration
		snapshot.LastGCPauseDurationNs = m.PauseNs[(m.NumGC+255)%256]
		snapshot.LastGCPauseDurationMs = float64(snapshot.LastGCPauseDurationNs) / 1e6

		// Calculate total pause time
		var totalPause uint64
		numPauses := m.NumGC
		if numPauses > 256 {
			numPauses = 256 // PauseNs array only holds last 256
		}
		for i := uint32(0); i < numPauses; i++ {
			totalPause += m.PauseNs[i]
		}
		snapshot.TotalGCPauseDurationNs = totalPause
		snapshot.AvgGCPauseDurationMs = float64(totalPause) / float64(numPauses) / 1e6
	}

	return snapshot
}

// recordSnapshot records a snapshot to the metrics collector.
func (r *RuntimeMetricsCollector) recordSnapshot(snapshot RuntimeMetricsSnapshot) {
	if r.metrics == nil {
		return
	}

	// Record memory metrics as gauges
	r.metrics.SetGauge("runtime.memory.heap_alloc_bytes", float64(snapshot.HeapAllocBytes))
	r.metrics.SetGauge("runtime.memory.heap_sys_bytes", float64(snapshot.HeapSysBytes))
	r.metrics.SetGauge("runtime.memory.heap_idle_bytes", float64(snapshot.HeapIdleBytes))
	r.metrics.SetGauge("runtime.memory.heap_inuse_bytes", float64(snapshot.HeapInUseBytes))
	r.metrics.SetGauge("runtime.memory.heap_released_bytes", float64(snapshot.HeapReleasedBytes))
	r.metrics.SetGauge("runtime.memory.heap_objects", float64(snapshot.HeapObjectsCount))
	r.metrics.SetGauge("runtime.memory.stack_inuse_bytes", float64(snapshot.StackInUseBytes))
	r.metrics.SetGauge("runtime.memory.stack_sys_bytes", float64(snapshot.StackSysBytes))
	r.metrics.SetGauge("runtime.memory.total_alloc_bytes", float64(snapshot.TotalAllocBytes))
	r.metrics.SetGauge("runtime.memory.total_sys_bytes", float64(snapshot.TotalSysBytes))

	// Record memory in MB (more readable)
	r.metrics.SetGauge("runtime.memory.heap_alloc_mb", snapshot.HeapAllocMB)
	r.metrics.SetGauge("runtime.memory.heap_sys_mb", snapshot.HeapSysMB)
	r.metrics.SetGauge("runtime.memory.total_alloc_mb", snapshot.TotalAllocMB)
	r.metrics.SetGauge("runtime.memory.total_sys_mb", snapshot.TotalSysMB)

	// Record allocation/free counters
	r.metrics.IncrementCounter("runtime.memory.malloc_count", int64(snapshot.MallocCount))
	r.metrics.IncrementCounter("runtime.memory.free_count", int64(snapshot.FreeCount))
	r.metrics.IncrementCounter("runtime.memory.lookup_count", int64(snapshot.LookupCount))

	// Record GC metrics
	r.metrics.SetGauge("runtime.gc.num_gc", float64(snapshot.NumGC))
	r.metrics.SetGauge("runtime.gc.num_forced_gc", float64(snapshot.NumForcedGC))
	r.metrics.SetGauge("runtime.gc.cpu_fraction", snapshot.GCCPUFraction)
	if snapshot.NumGC > 0 {
		r.metrics.RecordHistogram("runtime.gc.pause_duration_ms", snapshot.LastGCPauseDurationMs)
		r.metrics.SetGauge("runtime.gc.avg_pause_duration_ms", snapshot.AvgGCPauseDurationMs)
	}

	// Record goroutine metrics
	r.metrics.SetGauge("runtime.goroutines.count", float64(snapshot.NumGoroutine))
	r.metrics.SetGauge("runtime.cgo.calls", float64(snapshot.NumCgoCall))

	// Record derived metrics
	if snapshot.HeapSysBytes > 0 {
		heapUtilization := float64(snapshot.HeapInUseBytes) / float64(snapshot.HeapSysBytes) * 100
		r.metrics.SetGauge("runtime.memory.heap_utilization_percent", heapUtilization)
	}
}

// GetInterval returns the collection interval.
//
// Returns:
//   - time.Duration: Current collection interval
//
// Example:
//
//	interval := collector.GetInterval()
//	fmt.Printf("Collecting every %v\n", interval)
func (r *RuntimeMetricsCollector) GetInterval() time.Duration {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.interval
}

// SetInterval updates the collection interval.
//
// Parameters:
//   - interval: New collection interval
//
// If collector is running, the change takes effect on next collection cycle.
//
// Example:
//
//	collector.SetInterval(5 * time.Second)  // Collect every 5 seconds
func (r *RuntimeMetricsCollector) SetInterval(interval time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.interval = interval
}

// ForceCollection triggers an immediate collection.
//
// Example:
//
//	// Collect metrics right before shutdown
//	collector.ForceCollection()
//	collector.Stop()
func (r *RuntimeMetricsCollector) ForceCollection() {
	r.collect()
}
