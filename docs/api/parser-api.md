# Parser API Reference

The GoMeta Parser package provides comprehensive parsing capabilities for Go source code.

## Complete Documentation

For complete Parser API documentation, see:
- **[Parser Package README](../../modules/parser/README.md)** - Complete parser API reference with:
  - AST parsing capabilities
  - Annotation system
  - Metadata extraction
  - Type resolution
  - Package discovery
  - Serialization formats

## Quick Links

- Source: `modules/parser/`
- Tests: `modules/parser/*_test.go`
- Examples: `examples/parser/`

## Key APIs

- `Parser` interface - Main parsing interface
- `ParseFile()` - Parse single Go file
- `ParsePackage()` - Parse entire package
- `ExtractAnnotations()` - Extract custom annotations
- `ResolveTypes()` - Type resolution
- `DiscoverPackages()` - Package discovery

See the [Parser README](../../modules/parser/README.md) for detailed API documentation.
