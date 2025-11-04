// Package generator provides template-based code generation capabilities for
// the GoMeta-HTTP framework. It transforms parsed struct metadata into various
// code artifacts (handlers, services, repositories, migrations, tests, etc.)
// using Go templates and produces formatted, importable Go source files.
//
// # Overview
//
// The generator module is the second critical stage in the GoMeta pipeline.
// It consumes struct metadata produced by the parser module, loads templates
// from the template module, executes template rendering with struct data as
// context, formats the generated code, and writes files to the configured
// output directory.
//
// The generator runs with critical priority (PriorityCritical) and depends
// on both the parser and template modules. It supports multiple generation
// targets, allowing selective code generation based on project needs.
//
// # Core Components
//
// The generator package consists of several specialized components:
//
//   - **GeneratorModule**: Main module orchestrating the generation process
//   - **ResultCollector**: Aggregates generation results and statistics
//   - **FileWriter**: Handles file I/O with overwrite protection
//   - **Formatter**: Code formatting and import management
//   - **GeneratorConfig**: Configuration for generation behavior
//   - **GenerationTarget**: Enum of supported generation targets
//
// # Generation Workflow
//
// The generator executes the following workflow during Process():
//
//  1. **Retrieve Parser Data**: Get enriched structs from Context
//  2. **Load Templates**: Retrieve template registry from template module
//  3. **Target Selection**: Determine which targets to generate based on config
//  4. **Template Execution**: For each target and struct:
//       - Select appropriate template
//       - Prepare template context data
//       - Execute template rendering
//       - Collect rendered output
//  5. **Code Formatting**: Run gofmt and goimports on generated code
//  6. **File Writing**: Write formatted code to output directory
//  7. **Result Collection**: Aggregate statistics and metadata
//  8. **Event Publishing**: Notify other modules of generation completion
//  9. **Context Storage**: Store generation results in Context
//
// # Generation Targets
//
// The generator supports multiple generation targets, each producing specific
// code artifacts:
//
//   - **model**: Model struct definitions with field tags
//   - **handler**: HTTP handler functions for CRUD operations
//   - **service**: Business logic service layer
//   - **migration**: Database migration SQL files
//   - **repository**: Data access layer with CRUD methods
//   - **validator**: Validation functions and structs
//   - **dto**: Data Transfer Objects for API requests/responses
//   - **test**: Test suites for generated code
//
// Targets can be configured to generate all or a subset of artifacts.
//
// # Template Integration
//
// The generator relies on the template module for template loading and
// management. Templates are organized by target type:
//
//   - templates/model.go.tmpl
//   - templates/handler.go.tmpl
//   - templates/service.go.tmpl
//   - templates/migration.sql.tmpl
//   - templates/repository.go.tmpl
//   - templates/validator.go.tmpl
//   - templates/dto.go.tmpl
//   - templates/test.go.tmpl
//
// Custom templates can be specified via GeneratorConfig.TemplateOverrides.
//
// # Data Structures
//
// ## GeneratorModule
//
// The main module type that implements the core.Module interface:
//
//   - Name(): Returns "generator"
//   - DependsOn(): Returns ["parser", "template"]
//   - Priority(): Returns core.PriorityCritical
//   - Init(): Validates configuration
//   - Process(): Executes generation workflow
//   - Shutdown(): Cleanup (currently no-op)
//
// ## GeneratorConfig
//
// Configuration controlling generation behavior:
//
//   - OutputDir: Base directory for generated files (default: "./generated")
//   - Targets: Which types of code to generate (default: all)
//   - TemplateOverrides: Custom template names per target
//   - EnableFormatting: Run gofmt on output (default: true)
//   - EnableImports: Run goimports on output (default: true)
//   - DryRun: Generate but don't write files (default: false)
//   - Overwrite: Overwrite existing files (default: false)
//
// ## GenerationTarget
//
// Strongly-typed enum of generation targets:
//
//   - TargetModel, TargetHandler, TargetService
//   - TargetMigration, TargetRepository, TargetValidator
//   - TargetDTO, TargetTest
//
// ## ResultCollector
//
// Aggregates generation results and provides statistics:
//
//   - File count per target
//   - Total lines of code generated
//   - Files skipped (already exist, no overwrite)
//   - Errors encountered
//   - Generation duration
//
// # Context Data Contracts
//
// ## Input Data (from parser module)
//
// The generator expects the following data in Context:
//
//   - **parser.enriched_structs**: Parsed structs with metadata ([]*parser.EnrichedStruct)
//   - **parser.struct_metadata**: Metadata with relationships ([]*parser.StructMetadata)
//   - **parser.relationships**: Relationship map (map[string][]parser.Relationship)
//
// ## Output Data (stored by generator)
//
// After successful generation, the module stores:
//
//   - **generator.config**: Generator configuration (*GeneratorConfig)
//   - **generator.results**: Generation results (*GenerationResults)
//   - **generator.file_count**: Total files generated (int)
//   - **generator.targets_completed**: Completed targets ([]GenerationTarget)
//
// # Events
//
// The generator publishes the following events via EventBus:
//
//   - **before.generate**: Before starting generation (includes config)
//   - **target.start**: Before generating each target (includes target name)
//   - **target.complete**: After completing each target (includes file count)
//   - **after.generate**: After all generation completes (includes results)
//
// Other modules can subscribe to these events for monitoring, logging, or
// post-processing.
//
// # Code Formatting
//
// ## gofmt Integration
//
// When EnableFormatting is true (default), the generator runs gofmt on all
// generated Go files to ensure:
//
//   - Consistent indentation
//   - Proper spacing
//   - Standard Go formatting
//
// ## goimports Integration
//
// When EnableImports is true (default), the generator runs goimports to:
//
//   - Add missing import statements
//   - Remove unused imports
//   - Organize imports into groups (stdlib, external, internal)
//   - Fix import paths
//
// Formatting errors are logged but don't fail generation. Files with
// formatting errors are written with original content.
//
// # File Writing
//
// ## Output Directory Structure
//
// Generated files are organized by target type:
//
//	generated/
//	├── models/         # TargetModel output
//	├── handlers/       # TargetHandler output
//	├── services/       # TargetService output
//	├── migrations/     # TargetMigration output
//	├── repositories/   # TargetRepository output
//	├── validators/     # TargetValidator output
//	├── dto/            # TargetDTO output
//	└── tests/          # TargetTest output
//
// ## Overwrite Protection
//
// By default (Overwrite: false), the generator skips files that already exist.
// This prevents accidental overwrites of hand-written code. Enable Overwrite
// to regenerate files unconditionally.
//
// ## Dry Run Mode
//
// When DryRun is true, the generator executes templates and formatting but
// doesn't write files. Useful for:
//
//   - Validating templates
//   - Testing configuration
//   - Preview generation output
//   - CI/CD verification
//
// # Error Handling
//
// The generator returns errors in the following scenarios:
//
//   - **Missing parser data**: enriched_structs not found in Context
//   - **Invalid configuration**: OutputDir empty, invalid targets
//   - **Template execution failed**: Syntax errors, missing template functions
//   - **Formatting failed**: gofmt/goimports errors (logged, not fatal)
//   - **File write failed**: Permission errors, disk full
//
// All errors include context about which target/struct failed for debugging.
//
// # Module Integration
//
// ## Dependencies
//
// The generator depends on these modules:
//
//   - **parser**: Provides struct metadata for template execution
//   - **template**: Provides template registry and rendering engine
//
// Both dependencies must complete successfully before generator runs.
//
// ## Dependents
//
// These modules may depend on generator output:
//
//   - **migration**: Uses generated migration files
//   - **compiler**: Compiles generated code
//   - **builder**: Packages generated artifacts
//   - **test**: Tests generated code
//
// ## Priority
//
// The generator runs with PriorityCritical (highest priority) to ensure
// generated code is available for compilation and testing modules.
//
// # Configuration
//
// Generator behavior is configured via GeneratorConfig:
//
//	config := &generator.GeneratorConfig{
//	    OutputDir:        "./generated",
//	    Targets:          []generator.GenerationTarget{
//	        generator.TargetModel,
//	        generator.TargetHandler,
//	        generator.TargetService,
//	    },
//	    EnableFormatting: true,
//	    EnableImports:    true,
//	    DryRun:           false,
//	    Overwrite:        false,
//	}
//
//	gen := generator.NewWithConfig(config)
//
// Default configuration generates all targets with formatting enabled.
//
// # Performance Considerations
//
// ## Template Caching
//
// Templates are loaded once by the template module and reused for all
// structs. No per-struct template parsing overhead.
//
// ## Parallel Generation
//
// Current implementation generates targets sequentially. For large projects
// (100+ structs), consider parallel target generation with goroutines and
// sync.WaitGroup. Each target is independent and can be generated concurrently.
//
// ## Formatting Overhead
//
// gofmt and goimports add ~50ms per file. For large generations (1000+ files),
// formatting can take several seconds. Consider disabling for draft generations
// and enabling for final output.
//
// ## Memory Usage
//
// The generator holds all generated code in memory before writing. For very
// large projects (10,000+ files), memory usage can reach several GB. Consider
// streaming writes for extremely large generations.
//
// # Testing
//
// ## Unit Tests
//
// Each component has comprehensive unit tests:
//
//   - generator_test.go: Main module tests
//   - formatter_test.go: Code formatting tests
//   - writer_test.go: File writing tests
//   - result_test.go: Result collection tests
//   - types_test.go: Configuration validation tests
//
// ## Integration Tests
//
// Integration tests verify end-to-end generation with real templates and
// struct data in the testdata/ directory.
//
// ## Test Coverage
//
// Current coverage: 85%+ for core generation logic.
// Run coverage: go test -coverprofile=coverage.out ./modules/generator/
//
// # Usage Examples
//
// ## Basic Usage
//
// Create and run the generator module:
//
//	cfg := core.DefaultConfig()
//	logger := core.NewLogger(cfg.Logging)
//	ctx := core.NewContext(cfg, logger)
//
//	// Run parser first
//	parser := parser.NewParser()
//	parser.Init(ctx)
//	parser.Process(ctx)
//
//	// Run template loader
//	tmpl := template.New()
//	tmpl.Init(ctx)
//	tmpl.Process(ctx)
//
//	// Run generator
//	gen := generator.New()
//	gen.Init(ctx)
//	gen.Process(ctx)
//
//	// Check results
//	results, _ := ctx.Get("generator.results")
//	fmt.Printf("Generated %d files\n", results.(*generator.GenerationResults).FileCount)
//
// ## Custom Configuration
//
// Generate only specific targets:
//
//	config := &generator.GeneratorConfig{
//	    OutputDir: "./api/generated",
//	    Targets: []generator.GenerationTarget{
//	        generator.TargetHandler,
//	        generator.TargetService,
//	    },
//	    EnableFormatting: true,
//	    EnableImports:    true,
//	    Overwrite:        false,
//	}
//
//	gen := generator.NewWithConfig(config)
//	gen.Init(ctx)
//	gen.Process(ctx)
//
// ## Dry Run Mode
//
// Preview generation without writing files:
//
//	config := generator.DefaultGeneratorConfig()
//	config.DryRun = true
//
//	gen := generator.NewWithConfig(config)
//	gen.Init(ctx)
//	gen.Process(ctx)
//
//	// Results show what would be generated
//	results, _ := ctx.Get("generator.results")
//	for _, file := range results.(*generator.GenerationResults).Files {
//	    fmt.Printf("Would generate: %s (%d lines)\n", file.Path, file.Lines)
//	}
//
// ## Event Subscription
//
// Monitor generation progress:
//
//	ctx.EventBus.Subscribe("target.complete", func(data interface{}) {
//	    eventData := data.(map[string]interface{})
//	    target := eventData["target"].(generator.GenerationTarget)
//	    count := eventData["file_count"].(int)
//	    fmt.Printf("Completed %s: %d files\n", target, count)
//	})
//
//	gen := generator.New()
//	gen.Init(ctx)
//	gen.Process(ctx)
//
// ## Custom Templates
//
// Use custom templates for specific targets:
//
//	config := generator.DefaultGeneratorConfig()
//	config.TemplateOverrides = map[generator.GenerationTarget]string{
//	    generator.TargetHandler: "custom-handler.tmpl",
//	    generator.TargetService: "custom-service.tmpl",
//	}
//
//	gen := generator.NewWithConfig(config)
//	gen.Init(ctx)
//	gen.Process(ctx)
//
// # Best Practices
//
// ## Template Design
//
// Design templates for maintainability:
//
//   - Keep templates simple and focused
//   - Extract complex logic to template functions
//   - Use descriptive variable names
//   - Add comments for non-obvious logic
//   - Test templates with representative data
//
// ## Output Organization
//
// Organize generated code for clarity:
//
//   - One file per struct per target
//   - Group related files in subdirectories
//   - Use consistent file naming (user_handler.go, post_service.go)
//   - Separate generated code from hand-written code
//
// ## Regeneration Strategy
//
// Decide on regeneration approach:
//
//   - **Full regeneration**: Delete output directory, regenerate all
//   - **Incremental**: Use Overwrite:false, manual cleanup for removed models
//   - **Mixed**: Generate some targets fresh, preserve others
//
// ## Version Control
//
// Handle generated code in version control:
//
//   - **Commit generated code**: Ensures reproducibility, easier code review
//   - **Ignore generated code**: Cleaner diffs, regenerate on build
//   - **Hybrid**: Commit critical files, ignore others
//
// The GoMeta project recommends committing generated code for transparency.
//
// # Common Patterns
//
// ## Handler Generation
//
// Generate CRUD handlers for a model:
//
//	// Input: User struct from parser
//	// Template: templates/handler.go.tmpl
//	// Output: generated/handlers/user_handler.go
//	//
//	// Generated functions:
//	//   - CreateUser(ctx echo.Context) error
//	//   - GetUser(ctx echo.Context) error
//	//   - ListUsers(ctx echo.Context) error
//	//   - UpdateUser(ctx echo.Context) error
//	//   - DeleteUser(ctx echo.Context) error
//
// ## Service Layer Generation
//
// Generate business logic services:
//
//	// Input: User struct with validation rules
//	// Template: templates/service.go.tmpl
//	// Output: generated/services/user_service.go
//	//
//	// Generated functions:
//	//   - func (s *UserService) Create(user *User) error
//	//   - func (s *UserService) GetByID(id int) (*User, error)
//	//   - func (s *UserService) List(filters) ([]*User, error)
//	//   - func (s *UserService) Update(user *User) error
//	//   - func (s *UserService) Delete(id int) error
//
// ## Migration Generation
//
// Generate database migrations:
//
//	// Input: User struct with @table annotation
//	// Template: templates/migration.sql.tmpl
//	// Output: generated/migrations/001_create_users.sql
//	//
//	// Generated SQL:
//	//   CREATE TABLE users (
//	//       id SERIAL PRIMARY KEY,
//	//       name VARCHAR(255) NOT NULL,
//	//       email VARCHAR(255) UNIQUE NOT NULL,
//	//       created_at TIMESTAMP DEFAULT NOW()
//	//   );
//
// # Troubleshooting
//
// ## Template Execution Errors
//
// **Problem**: Template execution fails with "undefined variable" or "can't
// evaluate field"
//
// **Solution**: Verify template context includes expected data. Check:
//   - Template variable names match struct fields
//   - Required data exists in parser output
//   - Template functions are registered
//
// ## Formatting Errors
//
// **Problem**: gofmt or goimports fails on generated code
//
// **Solution**: Check generated code for syntax errors:
//   - Missing package statement
//   - Incomplete statements
//   - Invalid Go syntax from template
//
// ## File Not Written
//
// **Problem**: Generated files not appearing in output directory
//
// **Solution**: Verify:
//   - OutputDir is writable
//   - File doesn't already exist (if Overwrite:false)
//   - DryRun is false
//   - No errors in logs
//
// ## Import Errors
//
// **Problem**: Generated code has missing or incorrect imports
//
// **Solution**:
//   - Ensure EnableImports is true
//   - Check template includes proper type references
//   - Run goimports manually on output for debugging
//
// # See Also
//
// Related documentation:
//
//   - [Parser Module](../parser/doc.go) - Provides input data for generator
//   - [Template Module](../template/doc.go) - Template loading and management
//   - [Core Package](../../core/doc.go) - Module interface and lifecycle
//   - [ARCHITECTURE.md](/Users/kousha/Sites/Local/GoMeta1/ARCHITECTURE.md) - System architecture
//   - [CLAUDE.md](/Users/kousha/Sites/Local/GoMeta1/CLAUDE.md) - Development patterns
//   - [MODULES.md](/Users/kousha/Sites/Local/GoMeta1/docs/TECHNICAL/MODULES.md) - Module system reference
//
// For more information about Go templates:
//   - https://golang.org/pkg/text/template/
//   - https://golang.org/pkg/html/template/
//
// For more information about Go formatting tools:
//   - https://golang.org/cmd/gofmt/
//   - https://godoc.org/golang.org/x/tools/cmd/goimports
package generator
