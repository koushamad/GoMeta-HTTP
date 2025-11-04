---
title: "GoMeta Compiler Module"
type: "module-readme"
description: "Critical build orchestration module for GoMeta that transforms validated source code into production-ready executables with multi-platform compilation, version stamping, cross-compilation, and artifact packaging"
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "compiler"
  - "build"
  - "cross-compilation"
  - "version-stamping"
  - "multi-platform"
  - "module"
  - "gometa"
  - "critical"
audience:
  - "developers"
  - "module-authors"
  - "devops"
structure:
  has_toc: true
  has_code_examples: true
  has_tables: true
  sections:
    - "Overview"
    - "Architecture"
    - "Usage"
    - "Configuration"
    - "Supported Platforms"
    - "Version Stamping"
    - "Build Process"
    - "Output Structure"
    - "Events"
    - "Result Data"
    - "Error Handling"
    - "Testing"
    - "Examples"
    - "Performance Considerations"
    - "Troubleshooting"
    - "Future Enhancements"
coverage: "Complete build orchestration with multi-platform compilation, version stamping, parallel builds, and checksum generation"
language: "go"
complexity: "advanced"
dependencies:
  - "builder"
related_documents: []
module_info:
  name: "compiler"
  priority: "P0"
  depends_on:
    - "builder"
  test_coverage: "TBD"
version: "1.0"
last_updated: "2025-11-04"
---

# Compiler Module

The Compiler module orchestrates the complete build process for GoMeta-generated applications, transforming validated source code into production-ready executables for multiple platforms.

## Overview

The Compiler module is a **critical module (Priority P0)** that depends on the Builder module. While the Builder module validates individual packages through compilation and testing, the Compiler module handles end-to-end build orchestration, multi-platform compilation, version stamping, and artifact packaging.

### Key Features

- **Multi-Platform Compilation**: Build for Linux, macOS, Windows (amd64, arm64, 386, arm)
- **Version Stamping**: Embed version info, git commit, build timestamp into binaries
- **Cross-Compilation**: Support for GOOS/GOARCH targeting
- **Build Configuration**: Flexible configuration for build flags, linker flags, tags
- **Parallel Builds**: Concurrent compilation for multiple platforms
- **Checksum Generation**: SHA256 checksums for all binaries
- **Event Publishing**: Build lifecycle events for monitoring

## Architecture

### Core Components

1. **compiler.go** - Module interface implementation and orchestration
2. **config.go** - Configuration management and validation
3. **types.go** - Core types and data structures
4. **version.go** - Version stamping and git integration
5. **executor.go** - Build command execution

### Dependency Chain

```
Parser → Template → Generator → Builder → Compiler
```

The Compiler module:
- **Depends on**: Builder (reads validated packages)
- **Priority**: P0 (Critical)
- **Writes to context**: `compiler.binaries`, `compiler.result`

## Usage

### Basic Usage

```go
import (
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/modules/compiler"
)

// Create compiler with default config
comp := compiler.New()

// Initialize
ctx := core.NewContext(cfg, logger)
if err := comp.Init(ctx); err != nil {
    log.Fatal(err)
}

// Process (compile)
if err := comp.Process(ctx); err != nil {
    log.Fatal(err)
}

// Get results
result, _ := ctx.Get("compiler.result")
```

### Custom Configuration

```go
config := &compiler.CompilerConfig{
    Targets: []compiler.PlatformTarget{
        {OS: "linux", Arch: "amd64"},
        {OS: "darwin", Arch: "amd64"},
        {OS: "windows", Arch: "amd64"},
    },
    MainPackages: []string{"./cmd/gometa"},
    OutputDir:    "dist",
    Version:      "1.0.0",
    BuildFlags:   []string{"-trimpath", "-v"},
    LDFlags:      []string{"-s", "-w"}, // Strip debug symbols
    Parallel:     4,
    GenerateChecksum: true,
    Timeout:      600, // 10 minutes
}

comp := compiler.NewWithConfig(config)
```

### Multiple Platforms

```go
config := compiler.DefaultConfig()

// Add multiple targets
config.AddTarget("linux", "amd64")
config.AddTarget("linux", "arm64")
config.AddTarget("darwin", "amd64")
config.AddTarget("darwin", "arm64")
config.AddTarget("windows", "amd64")

// Or with custom names
config.AddTargetWithName("windows", "amd64", "myapp.exe")

comp := compiler.NewWithConfig(config)
```

## Configuration

### CompilerConfig

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `Targets` | `[]PlatformTarget` | Current OS/Arch | Platform targets to build for |
| `MainPackages` | `[]string` | `["."]` | Main packages to compile |
| `OutputDir` | `string` | `"dist"` | Output directory for binaries |
| `Version` | `string` | `"dev"` | Version string to embed |
| `BuildFlags` | `[]string` | `["-trimpath"]` | Flags passed to go build |
| `LDFlags` | `[]string` | `[]` | Linker flags |
| `BuildTags` | `[]string` | `[]` | Build tags |
| `CGOEnabled` | `bool` | `false` | Enable CGO |
| `Parallel` | `int` | `NumCPU` | Parallel builds |
| `Incremental` | `bool` | `true` | Use build cache |
| `CacheDir` | `string` | `/tmp/gometa-build-cache` | Cache directory |
| `PackageFormat` | `PackageFormat` | `FormatTarGz` | Future: artifact format |
| `GenerateChecksum` | `bool` | `true` | Generate SHA256 checksums |
| `StripDebug` | `bool` | `false` | Strip debug symbols (-s -w) |
| `Timeout` | `int` | `600` | Build timeout in seconds |
| `Verbose` | `bool` | `false` | Verbose output |
| `ContinueOnError` | `bool` | `true` | Continue if one platform fails |

### Platform Targets

| Field | Type | Description |
|-------|------|-------------|
| `OS` | `string` | Target OS (linux, darwin, windows, freebsd, etc.) |
| `Arch` | `string` | Target architecture (amd64, arm64, 386, arm, etc.) |
| `CGOEnabled` | `bool` | Override CGO setting for this target |
| `BuildTags` | `[]string` | Platform-specific build tags |
| `LDFlags` | `[]string` | Platform-specific linker flags |
| `OutputName` | `string` | Custom output filename (optional) |

## Supported Platforms

### Operating Systems

- `linux` - Linux
- `darwin` - macOS
- `windows` - Windows
- `freebsd` - FreeBSD
- `openbsd` - OpenBSD
- `netbsd` - NetBSD
- `android` - Android
- `ios` - iOS

### Architectures

- `amd64` - 64-bit x86
- `386` - 32-bit x86
- `arm` - 32-bit ARM
- `arm64` - 64-bit ARM (Apple Silicon, etc.)
- `ppc64` - 64-bit PowerPC
- `ppc64le` - 64-bit PowerPC (little-endian)
- `mips` / `mipsle` - MIPS
- `mips64` / `mips64le` - 64-bit MIPS
- `s390x` - IBM System z
- `riscv64` - RISC-V 64-bit

## Version Stamping

The compiler automatically embeds version information into binaries using linker flags:

```go
// These variables will be set at build time:
var (
    Version   string // e.g., "1.0.0"
    Commit    string // e.g., "a1b2c3d"
    BuildDate string // e.g., "2025-11-04T00:00:00Z"
    BuildHost string // e.g., "build-server"
    GoVersion string // e.g., "go1.22.0"
)
```

Version stamping searches for these variables in:
- `{package}/version`
- `{package}/internal/version`
- `main` package

## Build Process

### Workflow

1. **Initialization**
   - Load and validate configuration
   - Create output directory
   - Initialize version stamper
   - Initialize build executor

2. **For Each Platform**
   - Set GOOS/GOARCH environment
   - Prepare build flags and linker flags
   - Add version stamping flags
   - Execute `go build`
   - Calculate binary checksum
   - Store binary info

3. **Result Aggregation**
   - Collect all binaries
   - Calculate statistics
   - Generate report
   - Store in context
   - Publish events

### Build Command

The compiler generates build commands like:

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
  go build \
    -trimpath \
    -ldflags "-s -w -X 'main.Version=1.0.0' -X 'main.Commit=a1b2c3d'" \
    -o dist/myapp-linux-amd64 \
    ./cmd/myapp
```

## Output Structure

```
dist/
├── myapp-linux-amd64
├── myapp-linux-arm64
├── myapp-darwin-amd64
├── myapp-darwin-arm64
└── myapp-windows-amd64.exe
```

## Events

The compiler publishes events during the build process:

- `compiler.complete` - Published when compilation succeeds with CompilationResult

Subscribe to events:

```go
ctx.EventBus.Subscribe("compiler.complete", func(data interface{}) {
    result := data.(*compiler.CompilationResult)
    fmt.Printf("Compiled %d binaries in %v\n",
        len(result.Binaries), result.Duration)
})
```

## Result Data

### CompilationResult

```go
type CompilationResult struct {
    Success   bool              // Overall success
    Binaries  []*BinaryInfo     // Compiled binaries
    Artifacts []*Artifact       // Future: packaged artifacts
    Errors    []*BuildError     // Compilation errors
    Warnings  []*BuildWarning   // Compilation warnings
    Stats     CompilationStats  // Statistics
    Duration  time.Duration     // Total duration
}
```

### BinaryInfo

```go
type BinaryInfo struct {
    Name      string          // Binary name
    Path      string          // Absolute path
    Size      int64           // File size in bytes
    Platform  PlatformTarget  // Target platform
    Checksum  string          // SHA256 checksum
    BuildTime time.Time       // When built
}
```

### CompilationStats

```go
type CompilationStats struct {
    TotalPackages    int           // Total packages
    SuccessfulBuilds int           // Successful builds
    FailedBuilds     int           // Failed builds
    TotalSize        int64         // Total size (bytes)
    BuildDuration    time.Duration // Build time
}
```

## Error Handling

The compiler supports two error handling modes:

### Fail Fast (ContinueOnError = false)

```go
config.ContinueOnError = false
```

Stops at first platform build failure.

### Continue on Error (ContinueOnError = true)

```go
config.ContinueOnError = true
```

Attempts to build all platforms even if some fail. All errors are collected in `CompilationResult.Errors`.

## Testing

Run tests with:

```bash
go test ./modules/compiler/...
```

Run with coverage:

```bash
go test -coverprofile=coverage.out ./modules/compiler/...
go tool cover -html=coverage.out
```

Run with race detection:

```bash
go test -race ./modules/compiler/...
```

## Examples

### Example 1: Single Platform Build

```go
config := compiler.DefaultConfig()
config.Version = "1.0.0"
config.MainPackages = []string{"./cmd/myapp"}

comp := compiler.NewWithConfig(config)
```

### Example 2: Multi-Platform Release

```go
config := &compiler.CompilerConfig{
    Targets: []compiler.PlatformTarget{
        {OS: "linux", Arch: "amd64"},
        {OS: "linux", Arch: "arm64"},
        {OS: "darwin", Arch: "amd64"},
        {OS: "darwin", Arch: "arm64"},
        {OS: "windows", Arch: "amd64"},
    },
    MainPackages: []string{"./cmd/myapp"},
    OutputDir:    "release",
    Version:      "1.2.3",
    BuildFlags:   []string{"-trimpath"},
    LDFlags:      []string{"-s", "-w"},
    Parallel:     5,
    StripDebug:   true,
}
```

### Example 3: Custom Binary Names

```go
config := compiler.DefaultConfig()
config.Targets = []compiler.PlatformTarget{
    {OS: "linux", Arch: "amd64", OutputName: "myapp"},
    {OS: "darwin", Arch: "amd64", OutputName: "myapp-mac"},
    {OS: "windows", Arch: "amd64", OutputName: "myapp.exe"},
}
```

## Performance Considerations

### Parallel Builds

Set `Parallel` to control concurrent builds:

```go
config.Parallel = runtime.NumCPU() // Use all CPUs
config.Parallel = 4                // Limit to 4
```

### Build Cache

Enable incremental builds:

```go
config.Incremental = true
config.CacheDir = "/path/to/cache"
```

### Timeouts

Set timeouts to prevent hanging builds:

```go
config.Timeout = 300 // 5 minutes
```

## Troubleshooting

### Build Failures

Check the compilation result for errors:

```go
if !result.Success {
    for _, err := range result.Errors {
        fmt.Printf("Error: %s\n", err.Error())
    }
}
```

### Cross-Compilation Issues

Some packages require CGO for certain platforms. Enable CGO if needed:

```go
target := compiler.PlatformTarget{
    OS:         "linux",
    Arch:       "amd64",
    CGOEnabled: true,
}
```

### Large Binaries

Strip debug symbols to reduce size:

```go
config.StripDebug = true
// Or manually:
config.AddLDFlag("-s")
config.AddLDFlag("-w")
```

## Future Enhancements

- Artifact packaging (tar.gz, zip)
- Container image generation
- Binary compression (UPX)
- Code signing
- Release automation

## Related Modules

- **Builder** (PO-062) - Validates packages before compilation
- **Generator** - Generates source code
- **Template** - Provides templates for generation

## References

- [Go Build Documentation](https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies)
- [Cross Compilation](https://go.dev/doc/install/source#environment)
- [Build Constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints)
