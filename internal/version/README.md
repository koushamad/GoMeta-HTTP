# internal/version

Version management package for GoMeta providing version information and build metadata.

## Package Overview

This package provides version constants, build-time variables, and utility functions for displaying version information in GoMeta applications.

## Features

- **Semantic Versioning**: Version, VersionMajor, VersionMinor, VersionPatch constants
- **Build Metadata**: GitCommit and BuildDate variables (set via -ldflags)
- **Version Formatting**: FullVersion() and ShortVersion() functions
- **Go Version Validation**: ValidateMinGoVersion() for runtime checks

## Usage

```go
import "github.com/kousha/gometa/internal/version"

// Get full version with build info
fmt.Println(version.FullVersion())
// Output: v1.0.0 (commit: abc1234, built: 2025-11-07T12:00:00Z, go: go1.24.0)

// Get short semantic version
fmt.Println(version.ShortVersion())
// Output: v1.0.0

// Access version constants
fmt.Printf("v%d.%d.%d\n", version.VersionMajor, version.VersionMinor, version.VersionPatch)
// Output: v1.0.0
```

## Build-Time Variables

Set version information during build:

```bash
go build -ldflags="-X github.com/kousha/gometa/internal/version.GitCommit=$(git rev-parse --short HEAD) \
                     -X github.com/kousha/gometa/internal/version.BuildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
```

## Status

✅ **Complete** - Migrated from core/version.go with full test coverage (14 tests passing)

## Testing

```bash
go test ./internal/version -v
```

Coverage: 100%

## Related

- Public API: `core/version_aliases.go` provides backward compatibility
- Phase 1 Core Foundation Refactoring
