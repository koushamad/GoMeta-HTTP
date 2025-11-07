# Testing Guide

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Overview

GoMeta-HTTP uses a comprehensive testing strategy with unit tests, integration tests, and end-to-end tests.

## Test Types

### Unit Tests

Test individual functions and methods in isolation.

**Location**: `*_test.go` files alongside source code

**Example**: `modules/parser/parser_test.go`

```go
func TestParser_Parse(t *testing.T) {
    parser := NewParser()
    yaml := `
    models:
      - name: User
        fields:
          - name: email
            type: string
    `

    ast, err := parser.Parse([]byte(yaml))
    if err != nil {
        t.Fatalf("Parse failed: %v", err)
    }

    if len(ast.Models) != 1 {
        t.Errorf("Expected 1 model, got %d", len(ast.Models))
    }
}
```

**Run**:
```bash
go test ./modules/parser/
```

### Integration Tests

Test interactions between modules.

**Location**: `tests/integration/`

**Example**: `tests/integration/pipeline_test.go`

```go
func TestPipeline_ParserToGenerator(t *testing.T) {
    runtime := core.NewRuntime()

    // Register modules
    runtime.RegisterModule(parser.NewParser())
    runtime.RegisterModule(generator.NewGenerator())

    // Setup context
    ctx := core.NewContext()
    ctx.Set("config.yaml", testYAML)

    // Run pipeline
    err := runtime.Run(ctx)
    if err != nil {
        t.Fatalf("Pipeline failed: %v", err)
    }

    // Verify results
    result := ctx.Get("generator.output")
    if result == nil {
        t.Fatal("No generator output")
    }
}
```

**Run**:
```bash
go test -tags=integration ./tests/integration/
```

### End-to-End Tests

Test complete workflows from CLI to generated code.

**Location**: `e2e/`

**Example**: `e2e/compile_test.go`

```go
func TestE2E_Compile(t *testing.T) {
    framework := NewFramework(t)
    defer framework.Cleanup()

    // Create test project
    framework.InitProject("testproject")

    // Write gometa.yaml
    framework.WriteYAML(`
    models:
      - name: Post
        fields:
          - name: title
            type: string
    `)

    // Run compile
    output, err := framework.RunCompile()
    if err != nil {
        t.Fatalf("Compile failed: %v\n%s", err, output)
    }

    // Verify generated files
    framework.AssertFileExists("models/post.go")
    framework.AssertFileContains("models/post.go", "type Post struct")
}
```

**Run**:
```bash
go test ./e2e/
```

## Running Tests

### All Tests

```bash
go test ./...
```

### With Coverage

```bash
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### With Race Detector

```bash
go test -race ./...
```

### Specific Module

```bash
go test ./modules/parser/
```

### Specific Test

```bash
go test ./modules/parser/ -run TestParser_Parse
```

### Verbose Output

```bash
go test -v ./...
```

## Test Fixtures

**Location**: `testdata/` directories

**Example**: `modules/parser/testdata/valid.yaml`

```go
func TestParser_WithFixture(t *testing.T) {
    data, err := os.ReadFile("testdata/valid.yaml")
    if err != nil {
        t.Fatal(err)
    }

    parser := NewParser()
    ast, err := parser.Parse(data)
    // ...
}
```

## Table-Driven Tests

```go
func TestParser_Parse_Cases(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    int
        wantErr bool
    }{
        {
            name:    "single model",
            input:   "models:\n  - name: User",
            want:    1,
            wantErr: false,
        },
        {
            name:    "multiple models",
            input:   "models:\n  - name: User\n  - name: Post",
            want:    2,
            wantErr: false,
        },
        {
            name:    "invalid yaml",
            input:   "invalid: [[[",
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            parser := NewParser()
            ast, err := parser.Parse([]byte(tt.input))

            if tt.wantErr {
                if err == nil {
                    t.Error("Expected error, got nil")
                }
                return
            }

            if err != nil {
                t.Fatalf("Unexpected error: %v", err)
            }

            if len(ast.Models) != tt.want {
                t.Errorf("Got %d models, want %d", len(ast.Models), tt.want)
            }
        })
    }
}
```

## Mocking

### Context Mocking

```go
func TestModule_WithMockContext(t *testing.T) {
    ctx := core.NewContext()

    // Setup mock data
    ctx.Set("parser.ast", &mockAST{})

    module := NewMyModule()
    err := module.Process(ctx)
    // ...
}
```

### EventBus Mocking

```go
func TestModule_Events(t *testing.T) {
    ctx := core.NewContext()

    // Subscribe to events
    var received Event
    ctx.EventBus.Subscribe("mymodule.event", func(evt Event) {
        received = evt
    })

    module := NewMyModule()
    module.Process(ctx)

    // Verify event published
    if received.Type != "mymodule.event" {
        t.Error("Event not published")
    }
}
```

## Test Helpers

**Location**: `tests/helpers/`

```go
// helpers/context.go
func NewTestContext() *core.Context {
    ctx := core.NewContext()
    ctx.Logger = NewTestLogger()
    return ctx
}

// helpers/ast.go
func NewTestAST(models ...string) *types.AST {
    // Create AST for testing
}
```

## CI/CD Testing

Tests run automatically on GitHub Actions:

**Workflow**: `.github/workflows/ci.yml`

```yaml
- name: Run Tests
  run: go test -v -race -coverprofile=coverage.out ./...

- name: Integration Tests
  run: go test -v -tags=integration ./tests/integration/

- name: E2E Tests
  run: go test -v ./e2e/
```

## Known Test Issues

**From Technical Debt Analysis**:

1. **Race Condition** - `modules/plugin/hot_reload_test.go:258`
   - Test skipped with race detector
   - TODO: Fix plugin manager race condition

2. **Event Timing** - `modules/admin/admin_test.go:271`
   - Test disabled due to async timing
   - FIXME: Implement synchronous test mode

3. **Filesystem Validation** - `tests/integration/pipeline_enhanced_test.go:72`
   - Test skipped
   - TODO: Fix filesystem validation issues

## Best Practices

1. **Test Naming**: `TestFunction_Scenario` pattern
2. **Arrange-Act-Assert**: Structure tests clearly
3. **Table-Driven**: Use for multiple similar cases
4. **Cleanup**: Use `defer` or `t.Cleanup()`
5. **Parallel Tests**: Use `t.Parallel()` when safe
6. **Fixtures**: Store test data in `testdata/`
7. **Coverage**: Aim for >80% on critical modules

## Coverage Goals

**Current Coverage**:
- Core: >90%
- Modules: 70-90%
- Overall: ~80%

**Critical Modules** (require >85%):
- core/
- modules/parser/
- modules/generator/
- modules/plugin/

## Related Documents

- [Getting Started](./getting-started.md)
- [Contributing Guide](./contributing.md)
- [Technical Debt Analysis](../refactoring/REDESIGN_AUDIT.md#15-technical-debt-analysis)

---

*See [E2E Testing Documentation](../refactoring/E2E_TESTING_DOCUMENTATION.md) for E2E framework details.*
