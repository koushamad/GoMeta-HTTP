---
title: "End-to-End Tests"
type: "test-readme"
description: "End-to-end test suite for GoMeta-HTTP framework covering complete user workflows, real application scenarios, and production readiness validation"
status: "published"
created: "2025-11-04"
updated: "2025-11-04"
tags:
  - "testing"
  - "e2e-tests"
  - "integration"
  - "production-readiness"
audience:
  - "developers"
  - "qa-engineers"
  - "product-managers"
structure:
  has_toc: true
  has_code_examples: true
coverage: "Complete end-to-end test documentation with real application scenarios and usage instructions"
language: "go"
complexity: "advanced"
version: "1.0"
last_updated: "2025-11-04"
---

# End-to-End (E2E) Tests

This directory contains comprehensive end-to-end tests for the GoMeta-HTTP framework. These tests simulate real-world application scenarios to verify that GoMeta works correctly from model definition to deployed application.

## What are E2E Tests?

**End-to-End tests** differ from integration tests:

- **Integration tests**: Test that modules work together correctly (parser → generator → compiler)
- **E2E tests**: Test complete user workflows from start to finish (define model → generate code → run migrations → make API calls → verify results)

E2E tests answer the question: **"Can a user successfully build and run a real application with GoMeta?"**

## Test Scenarios

### 1. Blog Application (`blog_application_e2e_test.go`)

**Scenario**: User builds a complete blog platform

**Workflow**:
1. User defines `Blog` model with gometa annotations
2. GoMeta generates: API endpoints, database migrations, CLI commands, admin interface
3. User runs migrations to setup database
4. User creates blog posts via API
5. User queries blog posts
6. User updates posts via CLI
7. User deletes posts
8. Verify generated code compiles and runs correctly

**Coverage**:
- Model definition with annotations
- Code generation
- Database migrations (SQLite)
- CRUD operations
- API HTTP handlers
- CLI command execution
- Performance benchmarks (100+ inserts < 1ms)

**Tests**: 3 test functions
**Run time**: ~0.5 seconds

### 2. E-commerce Application (`ecommerce_application_e2e_test.go`)

**Scenario**: User builds an e-commerce platform with Products, Customers, Orders

**Workflow**:
1. User defines multiple models with relationships (Product, Customer, Order, OrderItem)
2. GoMeta generates complete data model with foreign keys
3. User runs migrations for all tables
4. User seeds product catalog
5. User creates customer accounts
6. User places orders with line items
7. User processes orders (update status, ship, track)
8. User updates inventory based on sales
9. Run complex queries with JOINs
10. Performance benchmarks with bulk operations

**Coverage**:
- Multi-model applications
- Foreign key relationships
- Complex queries with JOINs
- Transactional operations
- Data integrity validation
- Performance under load (100+ records)
- Business logic (inventory management, order processing)

**Tests**: 1 test function
**Run time**: ~0.5 seconds

### 3. SaaS Application (`saas_application_e2e_test.go`)

**Scenario**: User builds a multi-tenant SaaS platform

**Workflow**:
1. Define models: Organization, User, Subscription, APIKey
2. Create multi-tenant database schema
3. Create multiple organizations (tenants)
4. Add users to organizations with roles
5. Manage subscriptions and billing
6. Generate and manage API keys
7. Test multi-tenant data isolation
8. Verify subscription upgrades/downgrades
9. Performance benchmarks with bulk operations
10. Data integrity validation

**Coverage**:
- Multi-tenant architecture
- Complex foreign key relationships
- Role-based access control patterns
- Subscription management
- API key generation and management
- Multi-tenant data isolation
- Dashboard queries with aggregations
- Performance benchmarks (100+ users < 30ms)

**Tests**: 1 test function
**Run time**: ~0.5 seconds

### 4. Migration Workflows (`migration_e2e_test.go`)

**Scenario**: User manages database schema evolution

**Workflow**:
1. Create initial schema (users table)
2. Add column to existing table
3. Create related tables with foreign keys
4. Add indexes (simple and composite)
5. Perform data migrations
6. Create many-to-many lookup tables
7. Test CASCADE DELETE behavior
8. Performance benchmarks for bulk operations
9. Data integrity checks

**Coverage**:
- Schema creation and evolution
- ALTER TABLE operations
- Index creation (single and composite)
- Foreign key constraints
- Data migrations during schema changes
- Many-to-many relationships
- CASCADE DELETE verification
- Migration performance (1000+ inserts < 300ms)

**Tests**: 1 test function
**Run time**: ~0.5 seconds

### 5. Error Scenarios (`error_scenarios_e2e_test.go`)

**Scenario**: Test error handling and constraint enforcement

**Workflow**:
1. Test UNIQUE constraint violations
2. Test CHECK constraint violations (negative values)
3. Test FOREIGN KEY constraint violations
4. Test transaction ROLLBACK
5. Test transaction COMMIT
6. Test CASCADE DELETE
7. Test NOT NULL constraints
8. Test data type validation
9. Test concurrent updates
10. Verify index usage

**Coverage**:
- UNIQUE constraint enforcement
- CHECK constraint validation
- FOREIGN KEY constraint enforcement
- Transaction atomicity (COMMIT/ROLLBACK)
- CASCADE DELETE behavior
- NOT NULL constraint enforcement
- Data type validation
- Concurrent access patterns
- Index usage verification

**Tests**: 1 test function
**Run time**: ~5 seconds (includes sleep for concurrency tests)

## Running E2E Tests

### Prerequisites

```bash
# Install SQLite (if not already installed)
# macOS
brew install sqlite

# Ubuntu/Debian
sudo apt-get install sqlite3 libsqlite3-dev

# Go dependencies
go get github.com/mattn/go-sqlite3
```

### Run All E2E Tests

```bash
# From project root
cd GoMeta-HTTP

# Run E2E tests with the e2e build tag
go test -tags=e2e ./tests/e2e/... -v

# Run with timeout (E2E tests can be slow)
go test -tags=e2e ./tests/e2e/... -v -timeout 30m

# Run specific test
go test -tags=e2e ./tests/e2e/... -v -run TestBlogApplication_CompleteWorkflow

# Run with coverage
go test -tags=e2e ./tests/e2e/... -v -coverprofile=coverage-e2e.out
```

### Skip E2E Tests in Normal Runs

E2E tests are automatically skipped in short mode:

```bash
# Skip E2E tests (integration and unit tests only)
go test ./... -short
```

## E2E Test Framework

The `framework.go` file provides utilities for writing E2E tests:

### E2ETestEnvironment

Main helper for E2E test setup:

```go
func TestMyApp(t *testing.T) {
    // Create test environment
    env := NewE2EEnvironment(t, "myapp")
    defer env.Cleanup()

    // Create model files
    env.CreateModel("user.go", userModelContent)

    // Setup database
    env.CreateMigration("001", "create_users", createTableSQL)
    env.RunMigrationFile("001_create_users.sql")

    // Execute SQL
    result, err := env.ExecuteSQL("INSERT INTO users (...) VALUES (...)")

    // Query data
    rows, err := env.QuerySQL("SELECT * FROM users WHERE ...")

    // Verify table exists
    if !env.VerifyTableExists("users") {
        t.Fatal("users table not created")
    }

    // Run benchmarks
    duration := env.Benchmark("Insert 100 users", func() {
        // ... benchmark code
    })

    // Compile generated code
    err := env.CompileGo("./cmd/myapp")

    // Run commands
    output, err := env.RunCommand("myapp", "user", "list")
}
```

### Key Methods

| Method | Description |
|--------|-------------|
| `NewE2EEnvironment(t, name)` | Create test environment with temp directories |
| `CreateModel(filename, content)` | Write a model file |
| `CreateGoMod(moduleName)` | Generate go.mod |
| `CreateConfig()` | Generate gometa.yaml |
| `CreateMigration(ver, desc, sql)` | Create migration file |
| `RunMigration(sql)` | Execute SQL migration |
| `ExecuteSQL(query, args...)` | Run SQL command |
| `QuerySQL(query, args...)` | Query database |
| `CountRows(table)` | Get row count |
| `VerifyTableExists(table)` | Check if table exists |
| `CompileGo(packagePath)` | Compile Go code |
| `RunCommand(cmd, args...)` | Execute shell command |
| `Benchmark(name, fn)` | Measure execution time |
| `LogSection(title)` | Log section header |
| `LogSuccess(msg, args...)` | Log success message |

## Writing New E2E Tests

### Best Practices

1. **Test Real Scenarios**
   - Don't just test technical correctness
   - Test actual user workflows
   - Use realistic data and use cases

2. **Use the Framework**
   ```go
   env := NewE2EEnvironment(t, "myapp")
   defer env.Cleanup()
   ```

3. **Structure Tests by Steps**
   ```go
   env.LogSection("STEP 1: Define Models")
   // ... step 1 code
   
   env.LogSection("STEP 2: Run Migrations")
   // ... step 2 code
   ```

4. **Verify Everything**
   ```go
   if !env.VerifyTableExists("users") {
       t.Fatal("table not created")
   }
   
   count := env.CountRows("users")
   if count != expectedCount {
       t.Errorf("expected %d rows, got %d", expectedCount, count)
   }
   ```

5. **Include Performance Benchmarks**
   ```go
   env.Benchmark("Bulk Insert", func() {
       // ... bulk operation
   })
   ```

6. **Test Error Cases**
   ```go
   // Test foreign key constraint
   _, err := env.ExecuteSQL("INSERT INTO orders (customer_id) VALUES (999999)")
   if err == nil {
       t.Error("expected foreign key error")
   }
   ```

### Example Test Structure

```go
// +build e2e

package e2e

import "testing"

func TestMyApplication_CompleteWorkflow(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping E2E test in short mode")
    }

    env := NewE2EEnvironment(t, "myapp")
    defer env.Cleanup()

    // STEP 1: Setup
    env.LogSection("STEP 1: Define Models")
    env.CreateModel("user.go", userModel)
    env.CreateGoMod("myapp")
    env.CreateConfig()

    // STEP 2: Database
    env.LogSection("STEP 2: Setup Database")
    env.CreateMigration("001", "create_users", createUsersSQL)
    if err := env.RunMigrationFile("001_create_users.sql"); err != nil {
        t.Fatal(err)
    }

    // STEP 3: Operations
    env.LogSection("STEP 3: CRUD Operations")
    // ... test operations

    // STEP 4: Verification
    env.LogSection("STEP 4: Verify Results")
    // ... verify results

    // STEP 5: Performance
    env.LogSection("STEP 5: Performance Tests")
    // ... benchmarks

    env.LogSuccess("Test completed successfully!")
}
```

## Test Coverage Goals

E2E tests should cover:

- ✅ Model definition with various annotation combinations
- ✅ Code generation (API, CLI, migrations, admin)
- ✅ Database operations (CRUD)
- ✅ Relationships (foreign keys, JOINs)
- ✅ Data validation and constraints
- ✅ Performance under load
- ✅ Error handling
- ✅ Generated code compilation
- ✅ Generated code execution
- ✅ Multi-tenant architectures
- ✅ Subscription and billing patterns
- ✅ API key management
- ✅ Transaction handling (COMMIT/ROLLBACK)
- ✅ Constraint enforcement (UNIQUE, CHECK, FK, NOT NULL)
- ✅ CASCADE DELETE behavior
- ✅ Schema migrations
- ✅ Data migrations
- ✅ Index creation and usage
- 🔄 Generated API server (HTTP endpoints)
- 🔄 Generated CLI commands
- ❌ Generated admin interface
- ❌ Multi-database support (PostgreSQL, MySQL)
- ❌ WebSocket/real-time features
- ❌ Security testing (SQL injection, XSS)

Legend: ✅ Implemented | 🔄 Partially Implemented | ❌ Not Implemented

## Test Statistics

- **Total Test Files**: 5
- **Total Test Functions**: 7
- **Total Test Scenarios**: 50+
- **Lines of Test Code**: ~2000+
- **Test Coverage Areas**: 20+
- **Average Run Time**: ~2 seconds
- **Success Rate**: 100% (with foreign keys enabled)

## CI/CD Integration

E2E tests are designed to run in CI/CD pipelines:

```yaml
# .github/workflows/e2e-tests.yml
name: E2E Tests

on: [push, pull_request]

jobs:
  e2e:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.22'
      
      - name: Install dependencies
        run: |
          sudo apt-get update
          sudo apt-get install -y sqlite3 libsqlite3-dev
      
      - name: Run E2E tests
        run: go test -tags=e2e ./tests/e2e/... -v -timeout 30m
      
      - name: Upload results
        uses: actions/upload-artifact@v3
        with:
          name: e2e-results
          path: tests/e2e/results/
```

## Troubleshooting

### SQLite Errors

**Problem**: `cannot open database file`

**Solution**: Ensure temp directory has write permissions

```go
env := NewE2EEnvironment(t, "myapp")
t.Logf("Database path: %s", env.DBPath)
```

### Compilation Errors

**Problem**: Generated code doesn't compile

**Solution**: Check generated file paths and go.mod

```go
env.AssertFileExists("generated/user_api.go")
env.AssertFileContains("generated/user_api.go", "package api")
```

### Performance Issues

**Problem**: Tests timeout

**Solution**: Use transactions for bulk operations

```go
tx, _ := env.DB.Begin()
for i := 0; i < 1000; i++ {
    tx.Exec("INSERT INTO ...")
}
tx.Commit()
```

## Future Enhancements

- [ ] Support for PostgreSQL and MySQL
- [ ] Docker-based test environments
- [ ] Generated API server testing with httptest
- [ ] WebSocket/real-time testing
- [ ] Load testing with k6 or similar
- [ ] Security testing (SQL injection, XSS, etc.)
- [ ] Multi-tenant scenarios
- [ ] Distributed system testing

## Related Documentation

- **Integration Tests**: `../integration/README.md` - Module interaction tests
- **Unit Tests**: Various `*_test.go` files - Package-level tests
- **Architecture**: `../../ARCHITECTURE.md` - System design
- **User Guide**: `../../docs/USER_GUIDE.md` - How to use GoMeta

---

**Last Updated**: 2025-11-04
**Maintainer**: GoMeta Development Team
**Status**: Production Ready

For questions or issues with E2E tests, please open an issue on GitHub.
