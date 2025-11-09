# strings Package

Comprehensive string manipulation utilities for GoMeta code generation framework.

## Overview

The `pkg/utils/strings` package provides commonly needed string operations for code generation, including case conversion, pluralization, and template utilities.

## Features

### Case Conversion (`conversion.go`)

Convert between different string casing conventions:

```go
import "github.com/kousha/gometa/pkg/utils/strings"

// camelCase
strings.ToCamelCase("user_name")  // → "userName"

// PascalCase
strings.ToPascalCase("user_name") // → "UserName"

// snake_case
strings.ToSnakeCase("UserName")   // → "user_name"

// kebab-case
strings.ToKebabCase("UserName")   // → "user-name"

// SCREAMING_SNAKE_CASE
strings.ToScreamingSnakeCase("userName") // → "USER_NAME"

// Generic converter
strings.ConvertCase("user_name", strings.PascalCase) // → "UserName"
```

**Supported Case Styles:**
- `CamelCase` - `userName`
- `PascalCase` - `UserName`
- `SnakeCase` - `user_name`
- `KebabCase` - `user-name`
- `ScreamingSnakeCase` - `USER_NAME`

### Pluralization (`pluralize.go`)

English pluralization and singularization with support for irregular forms:

```go
// Regular plurals
strings.Pluralize("user")   // → "users"
strings.Pluralize("box")    // → "boxes"

// Irregular plurals
strings.Pluralize("person") // → "people"
strings.Pluralize("child")  // → "children"

// Uncountable words
strings.Pluralize("equipment") // → "equipment"

// Singularization
strings.Singularize("users")   // → "user"
strings.Singularize("people")  // → "person"

// Check if plural
strings.IsPlural("users")   // → true
strings.IsPlural("user")    // → false
```

**Handles:**
- Regular plurals (add s, es, ies)
- 30+ irregular plurals (person/people, child/children, etc.)
- 20+ uncountable words (equipment, information, etc.)
- Words ending in y, o, f/fe
- Latin/Greek origins (cactus/cacti, analysis/analyses)

### Template Utilities (`template.go`)

String formatting and manipulation for code generation:

```go
// Indentation
strings.Indent("code\nhere", 4) // → "    code\n    here"

// Comments
strings.Comment("TODO: fix this") // → "// TODO: fix this"
strings.BlockComment("Multi\nline") // → "/*\n * Multi\n * line\n */"

// Quoting
strings.Quote("hello")    // → "\"hello\""
strings.Unquote("\"hi\"") // → "hi"

// Text wrapping
strings.Wrap("This is a very long line", 20)
// → "This is a very long\nline"

// Padding
strings.PadLeft("5", 3)    // → "  5"
strings.PadRight("5", 3)   // → "5  "
strings.Center("hi", 5)    // → " hi  "

// Line operations
strings.Lines("a\nb\n\nc", true) // → []string{"a", "b", "c"}
strings.Join([]string{"a", "", "b"}, ", ") // → "a, b"

// Other utilities
strings.Truncate("Long text", 8)    // → "Long..."
strings.Repeat("*", 5, "")          // → "*****"
strings.Title("hello world")        // → "Hello World"
```

## Test Coverage

- **94.4% statement coverage**
- Comprehensive test suites for all functions
- Edge case testing (empty strings, special characters, etc.)
- Benchmark tests for performance validation

## Usage in GoMeta

These utilities are used throughout GoMeta for:

1. **Model Generation**: Converting field names between formats (DB → Go → JSON)
2. **Template Processing**: Formatting generated code with proper indentation
3. **API Generation**: Converting struct names to API routes (User → `/users`)
4. **Documentation**: Generating comments and formatting text
5. **File Organization**: Creating consistent file and directory names

## Examples

### Converting Database Column to Go Field

```go
dbColumn := "user_email_address"
goField := strings.ToPascalCase(dbColumn)  // → "UserEmailAddress"
jsonTag := strings.ToCamelCase(dbColumn)   // → "userEmailAddress"
```

### Generating REST API Route

```go
modelName := "UserProfile"
tableName := strings.ToSnakeCase(strings.Pluralize(modelName))
route := "/" + strings.ToKebabCase(tableName) // → "/user-profiles"
```

### Formatting Generated Code

```go
code := `func Example() {
return true
}`

formattedCode := strings.Indent(code, 4)
withComment := strings.Comment("Generated function") + "\n" + formattedCode
```

## Performance

All functions are optimized for code generation use cases:

- Case conversion: ~1-5 μs per operation
- Pluralization: ~2-10 μs per operation
- Template utilities: <1 μs for most operations

Benchmark results available via: `go test -bench . ./pkg/utils/strings/...`

## Design Decisions

1. **Zero External Dependencies**: Uses only Go standard library
2. **Immutable**: All functions return new strings, never modify inputs
3. **Unicode-Aware**: Properly handles international characters
4. **Fail-Safe**: Returns input on error rather than panicking
5. **Consistent API**: Similar function signatures across all utilities

## Known Limitations

1. **Case Preservation**: Only preserves simple case patterns (lowercase, UPPERCASE, Capitalized)
2. **Pluralization**: English-only; may not handle all edge cases perfectly
3. **Text Wrapping**: Breaks on whitespace only, doesn't handle hyphens

## Contributing

When adding new functions:

1. Add to appropriate file (conversion, pluralize, or template)
2. Include comprehensive godoc with examples
3. Write unit tests (aim for >90% coverage)
4. Add benchmarks for performance-critical functions
5. Update this README with usage examples

## License

Part of the GoMeta project. See main repository for license details.
