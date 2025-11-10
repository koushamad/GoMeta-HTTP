# GoMeta Profiling Guide

> **Comprehensive guide to profiling Go applications, analyzing performance bottlenecks, and generating flame graphs**

## Table of Contents

1. [Overview](#overview)
2. [CPU Profiling](#cpu-profiling)
3. [Memory Profiling](#memory-profiling)
4. [Goroutine Profiling](#goroutine-profiling)
5. [Block Profiling](#block-profiling)
6. [Flame Graphs](#flame-graphs)
7. [Runtime Profiling](#runtime-profiling)
8. [Production Profiling](#production-profiling)

---

## Overview

Go provides excellent profiling tools built into the standard library. This guide covers how to use them effectively with GoMeta.

### Profiling Types

| Profile Type | Measures | Use Case |
|-------------|----------|----------|
| **CPU** | CPU time spent in functions | Find computational bottlenecks |
| **Memory (Heap)** | Memory allocations | Find allocation hot spots |
| **Goroutine** | Goroutine stacks | Detect goroutine leaks |
| **Block** | Blocking operations | Find synchronization issues |
| **Mutex** | Lock contention | Optimize concurrent access |

### Quick Start

```bash
# CPU profiling
go test -cpuprofile=cpu.prof -bench=. ./...

# Memory profiling
go test -memprofile=mem.prof -bench=. ./...

# Analyze with pprof
go tool pprof cpu.prof
```

---

## CPU Profiling

### Generate CPU Profile

#### From Tests

```bash
# Basic CPU profile
go test -cpuprofile=cpu.prof -bench=BenchmarkEventBus ./internal/events/

# With specific benchmark time
go test -cpuprofile=cpu.prof -bench=BenchmarkEventBus -benchtime=10s ./internal/events/

# All packages
go test -cpuprofile=cpu.prof -bench=. ./...
```

#### From Application

```go
package main

import (
    "os"
    "runtime/pprof"
)

func main() {
    // Start CPU profiling
    f, err := os.Create("cpu.prof")
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close()

    if err := pprof.StartCPUProfile(f); err != nil {
        log.Fatal(err)
    }
    defer pprof.StopCPUProfile()

    // Run your application
    runApplication()
}
```

### Analyze CPU Profile

#### Command-Line Analysis

```bash
# Interactive mode
go tool pprof cpu.prof

# Commands in pprof:
(pprof) top         # Show top CPU consumers
(pprof) top10       # Show top 10
(pprof) list <func> # Show annotated source
(pprof) web         # Generate call graph (requires graphviz)
(pprof) pdf         # Generate PDF report
(pprof) help        # Show all commands
```

#### Web Interface

```bash
# Start web interface
go tool pprof -http=:8080 cpu.prof

# Opens browser with:
# - Flame graph
# - Top view
# - Graph view
# - Peek view
# - Source view
```

#### Example Output

```
Showing nodes accounting for 2.50s, 83.33% of 3.00s total
      flat  flat%   sum%        cum   cum%
     1.20s 40.00% 40.00%      2.10s 70.00%  github.com/kousha/gometa/internal/events.(*EventBus).Publish
     0.60s 20.00% 60.00%      0.60s 20.00%  sync.(*RWMutex).RLock
     0.40s 13.33% 73.33%      0.40s 13.33%  runtime.mallocgc
     0.30s 10.00% 83.33%      0.30s 10.00%  runtime.memmove
```

**Reading the output**:
- `flat`: Time spent in this function only
- `cum`: Time spent in this function + callees
- `flat%`: Percentage of total CPU time
- `sum%`: Cumulative percentage

### Optimization Workflow

#### 1. Identify Hot Functions

```bash
go tool pprof cpu.prof

(pprof) top20
# Look for functions with high flat% (> 5%)
```

#### 2. Analyze Function Source

```bash
(pprof) list EventBus.Publish

# Output shows line-by-line CPU usage:
Total: 3.00s
ROUTINE ======================== github.com/kousha/gometa/internal/events.(*EventBus).Publish
     1.20s      2.10s (flat, cum) 70.00% of Total
         .          .     45:func (eb *EventBus) Publish(eventType, source string, data interface{}) {
         .          .     46:    eb.mu.RLock()              // Minimal overhead
         .      600ms     47:    defer eb.mu.RUnlock()
     200ms      200ms     48:    handlers := eb.handlers[eventType]
         .          .     49:
     800ms      800ms     50:    for _, handler := range handlers {
         .          .     51:        handler(Event{...})    // Most CPU time here
         .          .     52:    }
     200ms      200ms     53:}
```

#### 3. Generate Visual Call Graph

```bash
# Requires graphviz: brew install graphviz
go tool pprof -pdf cpu.prof > callgraph.pdf

# Or in interactive mode:
(pprof) pdf
```

#### 4. Compare Before/After

```bash
# Baseline
go test -cpuprofile=baseline.prof -bench=. ./...

# After optimization
go test -cpuprofile=optimized.prof -bench=. ./...

# Compare
go tool pprof -base=baseline.prof optimized.prof

(pprof) top
# Shows relative improvements
```

### CPU Profiling Best Practices

#### 1. Profile Realistic Workloads

```bash
# TOO SHORT: Results may not be representative
go test -cpuprofile=cpu.prof -bench=. -benchtime=100ms ./...

# GOOD: Longer run for accuracy
go test -cpuprofile=cpu.prof -bench=. -benchtime=5s ./...
```

#### 2. Exclude Setup Code

```go
func BenchmarkProcess(b *testing.B) {
    // Setup (not profiled)
    ctx := setupContext()
    module := NewModule()

    // Start profiling here
    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        module.Process(ctx)
    }
}
```

#### 3. Profile Production Code

```go
// Add profiling flag
var cpuprofile = flag.String("cpuprofile", "", "write cpu profile to file")

func main() {
    flag.Parse()

    if *cpuprofile != "" {
        f, err := os.Create(*cpuprofile)
        if err != nil {
            log.Fatal(err)
        }
        defer f.Close()
        pprof.StartCPUProfile(f)
        defer pprof.StopCPUProfile()
    }

    runApplication()
}

// Run with: ./gometa -cpuprofile=cpu.prof
```

---

## Memory Profiling

### Generate Memory Profile

#### Heap Allocations

```bash
# Profile allocations
go test -memprofile=mem.prof -bench=. ./...

# Profile memory in-use
go test -memprofile=mem.prof -memprofilerate=1 -bench=. ./...
```

#### Memory Profile Types

```bash
# Analyze allocated space (total allocations)
go tool pprof -alloc_space mem.prof

# Analyze in-use space (current memory usage)
go tool pprof -inuse_space mem.prof

# Analyze allocation count
go tool pprof -alloc_objects mem.prof

# Analyze in-use object count
go tool pprof -inuse_objects mem.prof
```

### Analyze Memory Profile

#### Find Allocation Hot Spots

```bash
go tool pprof -alloc_space mem.prof

(pprof) top
# Shows functions allocating most memory

(pprof) list <func>
# Shows line-by-line allocations
```

#### Example Output

```
Showing nodes accounting for 512.50MB, 85.42% of 600.00MB total
      flat  flat%   sum%        cum   cum%
  210.00MB 35.00% 35.00%   210.00MB 35.00%  github.com/kousha/gometa/internal/events.(*EventBus).Publish
  150.00MB 25.00% 60.00%   150.00MB 25.00%  runtime.makeslice
   80.00MB 13.33% 73.33%    80.00MB 13.33%  runtime.mapassign
   72.50MB 12.08% 85.42%    72.50MB 12.08%  strings.Builder.grow
```

### Memory Optimization Techniques

#### 1. Pre-allocate Slices

```go
// BEFORE: Grows dynamically (multiple allocations)
func collectItems() []Item {
    items := []Item{}
    for i := 0; i < 1000; i++ {
        items = append(items, Item{})
    }
    return items
}

// AFTER: Pre-allocate (single allocation)
func collectItems() []Item {
    items := make([]Item, 0, 1000)
    for i := 0; i < 1000; i++ {
        items = append(items, Item{})
    }
    return items
}
```

#### 2. Reuse Buffers

```go
// Buffer pool
var bufferPool = sync.Pool{
    New: func() interface{} {
        return make([]byte, 4096)
    },
}

func process() {
    buf := bufferPool.Get().([]byte)
    defer bufferPool.Put(buf)

    // Use buffer
}
```

#### 3. Avoid String Concatenation

```go
// BEFORE: Multiple allocations
func buildString() string {
    s := ""
    for i := 0; i < 100; i++ {
        s += "line\n"
    }
    return s
}

// AFTER: Single allocation
func buildString() string {
    var sb strings.Builder
    sb.Grow(500)  // Pre-allocate
    for i := 0; i < 100; i++ {
        sb.WriteString("line\n")
    }
    return sb.String()
}
```

### Memory Profile Best Practices

#### 1. Use Escape Analysis

```bash
# Show which allocations escape to heap
go build -gcflags='-m' ./...

# Output:
# ./main.go:10:2: moved to heap: x
# ./main.go:15:2: y does not escape
```

#### 2. Benchmark Allocations

```go
func BenchmarkAllocs(b *testing.B) {
    b.ReportAllocs()  // Report allocs/op and B/op

    for i := 0; i < b.N; i++ {
        doWork()
    }
}
```

#### 3. Track Allocation Rate

```go
var m runtime.MemStats
runtime.ReadMemStats(&m)

allocRate := m.TotalAlloc / uint64(time.Since(start).Seconds())
log.Printf("Allocation rate: %.2f MB/s", float64(allocRate)/1024/1024)
```

---

## Goroutine Profiling

### Generate Goroutine Profile

```go
import (
    "runtime/pprof"
    "os"
)

func captureGoroutines() {
    f, err := os.Create("goroutine.prof")
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close()

    pprof.Lookup("goroutine").WriteTo(f, 0)
}
```

### Analyze Goroutine Profile

```bash
go tool pprof goroutine.prof

(pprof) top
# Shows goroutine counts by origin

(pprof) list <func>
# Shows where goroutines are created
```

### Detect Goroutine Leaks

#### Runtime Monitoring

```go
func monitorGoroutines() {
    ticker := time.NewTicker(10 * time.Second)
    defer ticker.Stop()

    for range ticker.C {
        count := runtime.NumGoroutine()
        log.Printf("Active goroutines: %d", count)

        if count > 1000 {
            log.Warn("Potential goroutine leak detected")
            captureGoroutineProfile()
        }
    }
}
```

#### Goroutine Leak Test

```go
func TestNoGoroutineLeak(t *testing.T) {
    before := runtime.NumGoroutine()

    // Run operation
    runOperation()

    // Wait for cleanup
    time.Sleep(100 * time.Millisecond)

    after := runtime.NumGoroutine()

    if after > before {
        t.Errorf("Goroutine leak detected: %d -> %d", before, after)
    }
}
```

---

## Block Profiling

### Enable Block Profiling

```go
import "runtime"

func main() {
    // Enable block profiling
    runtime.SetBlockProfileRate(1)

    // Run application
    runApplication()

    // Capture profile
    f, _ := os.Create("block.prof")
    defer f.Close()
    pprof.Lookup("block").WriteTo(f, 0)
}
```

### Analyze Block Profile

```bash
go tool pprof block.prof

(pprof) top
# Shows where goroutines block

(pprof) list <func>
# Shows blocking operations
```

### Common Blocking Issues

#### 1. Lock Contention

```go
// High contention
type Counter struct {
    mu    sync.Mutex
    value int64
}

func (c *Counter) Inc() {
    c.mu.Lock()
    c.value++
    c.mu.Unlock()
}

// Solution: Use atomic operations
type Counter struct {
    value atomic.Int64
}

func (c *Counter) Inc() {
    c.value.Add(1)
}
```

#### 2. Channel Blocking

```go
// Blocked sends
ch := make(chan int)
ch <- 42  // Blocks forever if no receiver

// Solution: Buffered channel or select
ch := make(chan int, 1)
select {
case ch <- 42:
case <-time.After(time.Second):
    log.Warn("Send timeout")
}
```

---

## Flame Graphs

### Generate Flame Graph

#### Using pprof Web Interface

```bash
# Automatic flame graph
go tool pprof -http=:8080 cpu.prof

# Opens browser with flame graph view
```

#### Using go-torch (Legacy)

```bash
# Install go-torch
go get github.com/uber/go-torch

# Generate flame graph
go-torch cpu.prof
```

#### Using Brendan Gregg's Tools

```bash
# Install FlameGraph tools
git clone https://github.com/brendangregg/FlameGraph.git

# Convert pprof to folded format
go tool pprof -raw cpu.prof | FlameGraph/stackcollapse-go.pl > folded.txt

# Generate flame graph
FlameGraph/flamegraph.pl folded.txt > flamegraph.svg

# View in browser
open flamegraph.svg
```

### Reading Flame Graphs

#### Structure

```
┌────────────────────────────────┐
│     Function A (50%)           │  <- Top: Leaf functions (doing work)
├────────┬───────────────────────┤
│  B     │    Function C (30%)   │  <- Middle: Call chain
├────────┴───────────────────────┤
│   main (100%)                  │  <- Bottom: Root function
└────────────────────────────────┘

Width: % of CPU time
Height: Call depth (not time)
```

#### Interpretation

- **Wide boxes**: Hot functions (spend lots of CPU time)
- **Tall stacks**: Deep call chains
- **Flat stacks**: Direct work in function
- **Color**: Different colors for readability

#### Example Analysis

```
Flame graph shows:

1. EventBus.Publish: 40% of CPU (very wide)
   - Most time spent in handler execution
   - Consider async handlers

2. sync.RWMutex.Lock: 15% of CPU (wide)
   - Lock contention detected
   - Consider lock-free alternatives

3. runtime.mallocgc: 10% of CPU (wide)
   - High allocation rate
   - Add object pooling
```

---

## Runtime Profiling

### Live Profiling with pprof Endpoints

#### Enable HTTP Endpoints

```go
import (
    "net/http"
    _ "net/http/pprof"
)

func main() {
    // Start pprof server
    go func() {
        log.Println(http.ListenAndServe("localhost:6060", nil))
    }()

    // Run application
    runApplication()
}
```

#### Available Endpoints

```bash
# List all profiles
curl http://localhost:6060/debug/pprof/

# Available profiles:
# /debug/pprof/profile      - CPU profile (30s default)
# /debug/pprof/heap         - Heap profile
# /debug/pprof/goroutine    - Goroutine stacks
# /debug/pprof/block        - Block profile
# /debug/pprof/mutex        - Mutex profile
# /debug/pprof/threadcreate - Thread creation profile
# /debug/pprof/allocs       - All memory allocations
```

#### Capture Profiles

```bash
# CPU profile (30 seconds)
curl http://localhost:6060/debug/pprof/profile > cpu.prof

# Custom duration
curl http://localhost:6060/debug/pprof/profile?seconds=60 > cpu.prof

# Heap profile
curl http://localhost:6060/debug/pprof/heap > heap.prof

# Goroutine profile
curl http://localhost:6060/debug/pprof/goroutine > goroutine.prof

# Analyze immediately
go tool pprof http://localhost:6060/debug/pprof/profile
```

### Continuous Profiling

#### Automatic Profile Collection

```go
type ProfileCollector struct {
    interval time.Duration
    storage  string
}

func NewProfileCollector(interval time.Duration, storage string) *ProfileCollector {
    return &ProfileCollector{
        interval: interval,
        storage:  storage,
    }
}

func (pc *ProfileCollector) Start(ctx context.Context) {
    ticker := time.NewTicker(pc.interval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            pc.collectProfiles()
        }
    }
}

func (pc *ProfileCollector) collectProfiles() {
    timestamp := time.Now().Format("20060102-150405")

    // CPU profile
    cpuFile := fmt.Sprintf("%s/cpu-%s.prof", pc.storage, timestamp)
    f, _ := os.Create(cpuFile)
    pprof.StartCPUProfile(f)
    time.Sleep(10 * time.Second)
    pprof.StopCPUProfile()
    f.Close()

    // Heap profile
    heapFile := fmt.Sprintf("%s/heap-%s.prof", pc.storage, timestamp)
    f, _ = os.Create(heapFile)
    pprof.WriteHeapProfile(f)
    f.Close()

    // Goroutine profile
    goroutineFile := fmt.Sprintf("%s/goroutine-%s.prof", pc.storage, timestamp)
    f, _ = os.Create(goroutineFile)
    pprof.Lookup("goroutine").WriteTo(f, 0)
    f.Close()
}
```

#### Usage

```go
func main() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    collector := NewProfileCollector(5*time.Minute, "/var/profiles")
    go collector.Start(ctx)

    runApplication()
}
```

---

## Production Profiling

### Safe Production Profiling

#### Rate Limiting

```go
type RateLimitedProfiler struct {
    mu       sync.Mutex
    lastTime time.Time
    minGap   time.Duration
}

func (p *RateLimitedProfiler) Profile(name string) error {
    p.mu.Lock()
    defer p.mu.Unlock()

    if time.Since(p.lastTime) < p.minGap {
        return fmt.Errorf("profiling rate limit exceeded")
    }

    // Capture profile
    f, err := os.Create(name)
    if err != nil {
        return err
    }
    defer f.Close()

    pprof.StartCPUProfile(f)
    time.Sleep(10 * time.Second)
    pprof.StopCPUProfile()

    p.lastTime = time.Now()
    return nil
}
```

#### Resource Protection

```go
// Limit concurrent profiles
var profileSem = make(chan struct{}, 1)

func safeProfile() error {
    select {
    case profileSem <- struct{}{}:
        defer func() { <-profileSem }()
        return captureProfile()
    default:
        return fmt.Errorf("profile already in progress")
    }
}
```

### Performance Impact

| Profile Type | CPU Overhead | Memory Overhead | Acceptable in Prod? |
|-------------|--------------|-----------------|---------------------|
| CPU (default) | ~5% | Minimal | Yes (short duration) |
| Heap | < 1% | ~10 MB | Yes |
| Goroutine | < 1% | ~1 MB | Yes |
| Block | ~5-10% | Minimal | Staging only |
| Mutex | ~10-20% | Minimal | Staging only |

### Production Profiling Best Practices

#### 1. On-Demand Profiling

```go
// Trigger via signal
func main() {
    signals := make(chan os.Signal, 1)
    signal.Notify(signals, syscall.SIGUSR1)

    go func() {
        for range signals {
            log.Println("Capturing CPU profile...")
            captureProfile("cpu.prof")
            log.Println("Profile saved")
        }
    }()

    runApplication()
}

// Trigger: kill -USR1 <pid>
```

#### 2. Sampled Profiling

```go
// Only profile 1% of requests
func handleRequest(w http.ResponseWriter, r *http.Request) {
    if rand.Float64() < 0.01 {
        ctx, span := startSpan(r.Context(), "request")
        defer span.End()
        r = r.WithContext(ctx)
    }

    processRequest(w, r)
}
```

#### 3. Profile Rotation

```go
// Keep only last N profiles
func rotateProfiles(dir string, keep int) error {
    files, err := filepath.Glob(filepath.Join(dir, "*.prof"))
    if err != nil {
        return err
    }

    if len(files) <= keep {
        return nil
    }

    // Sort by modification time
    sort.Slice(files, func(i, j int) bool {
        iInfo, _ := os.Stat(files[i])
        jInfo, _ := os.Stat(files[j])
        return iInfo.ModTime().After(jInfo.ModTime())
    })

    // Remove old profiles
    for _, f := range files[keep:] {
        os.Remove(f)
    }

    return nil
}
```

---

## Profiling Checklist

### Before Profiling

- [ ] Identify performance problem
- [ ] Create reproducible benchmark
- [ ] Establish baseline metrics
- [ ] Choose appropriate profile type

### During Profiling

- [ ] Run with representative workload
- [ ] Profile for sufficient duration (> 10s)
- [ ] Minimize external interference
- [ ] Capture multiple samples

### After Profiling

- [ ] Analyze top functions (> 5% CPU/memory)
- [ ] Generate visual reports (flame graphs)
- [ ] Identify optimization opportunities
- [ ] Create before/after comparison

### Post-Optimization

- [ ] Re-run benchmarks
- [ ] Verify improvement with benchstat
- [ ] Ensure no regressions in other areas
- [ ] Document optimization results

---

## Tools & Resources

### Essential Tools

```bash
# Go profiling tools
go tool pprof          # Profile analyzer
go tool trace          # Execution tracer

# Third-party tools
benchstat              # Benchmark comparison
go-torch               # Flame graph generator
pprof-web              # Web-based viewer
```

### Installation

```bash
# Install benchstat
go install golang.org/x/perf/cmd/benchstat@latest

# Install graphviz (for graph generation)
brew install graphviz  # macOS
apt install graphviz   # Linux
```

### External Resources

- [Go Blog: Profiling Go Programs](https://blog.golang.org/profiling-go-programs)
- [Go pprof Documentation](https://golang.org/pkg/runtime/pprof/)
- [Brendan Gregg: Flame Graphs](http://www.brendangregg.com/flamegraphs.html)
- [Practical Go: Performance](https://dave.cheney.net/practical-go/presentations/qcon-china.html)

---

## Summary

Effective profiling workflow:

1. **Identify** - Use benchmarks to find slow operations
2. **Profile** - Capture CPU/memory profiles
3. **Analyze** - Use pprof/flame graphs to find bottlenecks
4. **Optimize** - Apply targeted optimizations
5. **Verify** - Re-benchmark and compare results
6. **Monitor** - Continuous profiling in production

**Remember**: Profile first, optimize second. Premature optimization is the root of all evil.

---

**Document Version**: 1.0
**Last Updated**: 2025-11-11
**Author**: Claude Code AI
**Status**: Production-Ready
