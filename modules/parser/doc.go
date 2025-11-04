// Package parser provides Go source code parsing and metadata extraction
// capabilities for the GoMeta-HTTP code generation framework. It reads Go
// struct definitions from model files, extracts type information, parses
// directive annotations, detects relationships, and produces structured
// metadata for downstream modules.
//
// # Overview
//
// The parser module is the first stage in the GoMeta pipeline. It scans Go
// source files in the configured models directory, uses Go's AST (Abstract
// Syntax Tree) parser to extract struct definitions, enriches them with
// metadata, detects inter-struct relationships, and stores the results in
// the shared Context for consumption by generator, validator, and other modules.
//
// This module has no dependencies and runs with high priority (PriorityHigh)
// to ensure model metadata is available to all downstream modules.
//
// # Core Components
//
// The parser package consists of several specialized components:
//
//   - **ASTParser**: Go AST-based struct extraction from source files
//   - **AnnotationParser**: Directive comment extraction (@model, @table, @http, @policy)
//   - **TypeResolver**: Go type analysis and classification
//   - **TagParser**: Struct tag parsing (json, validate, db, etc.)
//   - **RelationshipDetector**: Inter-struct relationship detection
//   - **MetadataEnricher**: Type classification and cardinality analysis
//   - **Serializer**: JSON/YAML serialization for downstream consumption
//
// # Parser Workflow
//
// The parser executes the following workflow during Process():
//
//  1. **Package Discovery**: Find all .go files in models directory
//  2. **AST Parsing**: Parse Go source files into AST representations
//  3. **Struct Extraction**: Extract all exported struct definitions
//  4. **Annotation Parsing**: Extract directive comments from doc blocks
//  5. **Type Resolution**: Classify field types (primitive, reference, collection)
//  6. **Tag Parsing**: Parse and normalize struct field tags
//  7. **Metadata Enrichment**: Add type classification and cardinality
//  8. **Relationship Detection**: Analyze field types for inter-struct references
//  9. **Serialization**: Convert metadata to JSON for Context storage
// 10. **Event Publishing**: Notify other modules of parse completion
//
// # Data Structures
//
// ## Struct
//
// The Struct type represents a parsed Go struct with all extracted information:
//
//   - Name, package, file location
//   - Fields with types, tags, and annotations
//   - Doc comments and directive annotations
//   - Position information for error reporting
//
// ## Annotation
//
// Annotations represent directive comments extracted from struct doc blocks:
//
//   - @model: Identifies structs as data models
//   - @table: Specifies database table configuration
//   - @http: Defines custom HTTP routes and handlers
//   - @policy: Declares authorization policies
//
// Example annotations:
//
//	// @model: User
//	// @table: users schema=public pk=id
//	// @http: GET /api/users/{id}
//	// @policy: authenticated role=admin
//	type User struct {
//	    ID   int    `json:"id" db:"id,pk"`
//	    Name string `json:"name" validate:"required"`
//	}
//
// ## StructMetadata
//
// StructMetadata combines enriched struct data with relationship information:
//
//   - Enriched struct with type classification
//   - Relationship map showing dependencies
//   - Cardinality information (one-to-one, one-to-many, many-to-many)
//   - Foreign key detection
//
// ## Relationships
//
// The parser detects relationships by analyzing field types:
//
//   - **One-to-One**: Field type matches another struct
//   - **One-to-Many**: Field type is slice of another struct ([]OtherStruct)
//   - **Many-to-Many**: Detected via junction table patterns
//   - **Foreign Keys**: Identified by naming convention (StructNameID)
//
// # Context Data Contracts
//
// After successful parsing, the module stores the following data in Context:
//
//   - **parser.structs**: Raw extracted structs ([]*Struct)
//   - **parser.struct_count**: Number of structs found (int)
//   - **parser.enriched_structs**: Structs with type metadata ([]*EnrichedStruct)
//   - **parser.struct_metadata**: Complete metadata with relationships ([]*StructMetadata)
//   - **parser.json_schemas**: JSON-serialized metadata ([]string)
//   - **parser.relationships**: Relationship map (map[string][]Relationship)
//
// These keys follow the "module.key" naming convention for Context storage.
//
// # Events
//
// The parser publishes the following events via EventBus:
//
//   - **core.EventBeforeParse**: Before starting parse (includes model directory)
//   - **core.EventAfterParse**: After successful parse (includes struct count)
//
// Other modules can subscribe to these events to react to parse completion.
//
// # Type Classification
//
// The parser classifies Go types into categories for code generation:
//
//   - **Primitive**: bool, string, int, float, time.Time
//   - **Reference**: Pointer to another struct (*OtherStruct)
//   - **Collection**: Slice or array ([]Type, [N]Type)
//   - **Map**: Map type (map[K]V)
//   - **Interface**: Interface type
//   - **Struct**: Embedded struct type
//
// Type classification enables generators to produce appropriate code for
// validation, serialization, and database operations.
//
// # Tag Parsing
//
// The parser extracts and normalizes struct field tags:
//
//   - **json**: JSON serialization (json:"name,omitempty")
//   - **db**: Database column mapping (db:"column_name,pk")
//   - **validate**: Validation rules (validate:"required,email")
//   - **gometa**: GoMeta-specific directives (gometa:"skip")
//
// Tag parsing supports multiple formats:
//
//   - Standard Go tag format: `json:"name,omitempty"`
//   - Multi-tag format: `json:"name" validate:"required"`
//   - Property extraction: db:"name,pk,auto" → {name: "name", pk: true, auto: true}
//
// # Error Handling
//
// The parser returns errors in the following scenarios:
//
//   - **Package discovery failed**: Models directory not found or inaccessible
//   - **AST parsing failed**: Syntax errors in Go source files
//   - **Type resolution failed**: Unknown or unsupported type references
//   - **Serialization failed**: Cannot convert metadata to JSON
//
// All errors include file/line context for debugging.
//
// # Module Integration
//
// ## Dependencies
//
// The parser has no module dependencies (returns core.NoDependencies()).
// It runs first in the pipeline to provide data for all other modules.
//
// ## Dependents
//
// These modules depend on parser and consume its output:
//
//   - **generator**: Uses struct metadata for code generation
//   - **validator**: Uses type information for validation rules
//   - **migration**: Uses table annotations for SQL generation
//   - **policy**: Uses policy annotations for RBAC rules
//   - **admin**: Uses struct metadata for UI generation
//
// ## Priority
//
// The parser runs with PriorityHigh to ensure metadata is available early.
// This allows parallel execution of modules that don't depend on each other
// but all depend on the parser.
//
// # Configuration
//
// Parser behavior is configured via core.Config:
//
//   - **Config.Paths.Models**: Directory containing Go model files (required)
//   - **Config.Parser.SkipTests**: Skip *_test.go files (default: true)
//   - **Config.Parser.SkipVendor**: Skip vendor/ directories (default: true)
//   - **Config.Parser.Recursive**: Parse subdirectories (default: true)
//
// # Performance Considerations
//
// ## Caching
//
// The parser does not cache results between runs. Each Process() call
// re-parses all model files. For incremental builds, implement caching
// in a wrapper module or use file modification time checks.
//
// ## Concurrency
//
// AST parsing is CPU-intensive. The parser processes files sequentially
// but could be enhanced to parse multiple packages concurrently using
// goroutines. Current implementation prioritizes simplicity and correctness.
//
// ## Memory Usage
//
// The parser stores complete AST representations in memory during processing.
// For large codebases (1000+ structs), memory usage can reach 100MB+.
// Consider streaming serialization for very large projects.
//
// # Testing
//
// ## Unit Tests
//
// Each component has comprehensive unit tests:
//
//   - ast_parser_test.go: AST extraction tests
//   - annotations_test.go: Directive parsing tests
//   - type_resolver_test.go: Type classification tests
//   - tag_parser_test.go: Tag parsing tests
//   - relationships_test.go: Relationship detection tests
//   - metadata_test.go: Enrichment tests
//   - serialization_test.go: JSON/YAML serialization tests
//
// ## Integration Tests
//
// parser_integration_test.go provides end-to-end tests with real Go files
// in the testdata/ directory.
//
// ## Test Coverage
//
// Current coverage: 90%+ for core parsing logic.
// Run coverage: go test -coverprofile=coverage.out ./modules/parser/
//
// # Usage Examples
//
// ## Basic Usage
//
// Create and run the parser module:
//
//	cfg := core.DefaultConfig()
//	cfg.Paths.Models = "./models"
//	logger := core.NewLogger(cfg.Logging)
//	ctx := core.NewContext(cfg, logger)
//
//	parser := parser.NewParser()
//	if err := parser.Init(ctx); err != nil {
//	    log.Fatal(err)
//	}
//	if err := parser.Process(ctx); err != nil {
//	    log.Fatal(err)
//	}
//
//	// Access parsed data
//	structs, _ := ctx.Get("parser.structs")
//	fmt.Printf("Parsed %d structs\n", len(structs.([]*parser.Struct)))
//
// ## Accessing Metadata
//
// Retrieve and use parsed metadata:
//
//	metadata, ok := ctx.Get("parser.struct_metadata")
//	if !ok {
//	    log.Fatal("parser metadata not found")
//	}
//
//	for _, sm := range metadata.([]*parser.StructMetadata) {
//	    fmt.Printf("Struct: %s\n", sm.Struct.Name)
//	    fmt.Printf("  Fields: %d\n", len(sm.Struct.Fields))
//	    fmt.Printf("  Relationships: %d\n", len(sm.Relationships))
//	}
//
// ## Event Subscription
//
// React to parser events:
//
//	ctx.EventBus.Subscribe(core.EventAfterParse, func(data interface{}) {
//	    eventData := data.(map[string]interface{})
//	    count := eventData["struct_count"].(int)
//	    fmt.Printf("Parser found %d structs\n", count)
//	})
//
// ## Custom AST Parsing
//
// Use ASTParser directly for advanced scenarios:
//
//	astParser := parser.NewASTParser()
//	structs, err := astParser.ExtractStructsFromPackage("./models")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	for _, s := range structs {
//	    fmt.Printf("Found struct: %s with %d fields\n", s.Name, len(s.Fields))
//	}
//
// ## Annotation Extraction
//
// Parse annotations from struct doc comments:
//
//	annotations := parser.ParseAnnotations(docComments)
//	if annotations.Has("model") {
//	    modelName := annotations.Model.Value
//	    fmt.Printf("Model name: %s\n", modelName)
//	}
//	if annotations.Has("table") {
//	    tableName := annotations.Table.Properties["name"]
//	    schema := annotations.Table.Properties["schema"]
//	    fmt.Printf("Table: %s.%s\n", schema, tableName)
//	}
//
// # Best Practices
//
// ## Model Organization
//
// Organize models for optimal parsing:
//
//   - Place all models in configured models directory
//   - Use one file per model or group related models
//   - Export all model structs (capitalized names)
//   - Document models with directive comments
//
// ## Directive Comments
//
// Write clear, parseable directive comments:
//
//   - Place directives in struct doc block
//   - Use standard format: @directive: value
//   - Include properties: @table: users schema=public
//   - One directive per line
//
// ## Type Definitions
//
// Define types for reliable parsing:
//
//   - Use exported type names
//   - Avoid anonymous structs in fields
//   - Reference types from same package
//   - Use standard library types where possible
//
// ## Field Tags
//
// Write consistent field tags:
//
//   - Always include json tags
//   - Add validation rules
//   - Specify database column mappings
//   - Use standard formats
//
// # Common Patterns
//
// ## One-to-Many Relationship
//
//	type User struct {
//	    ID    int     `json:"id" db:"id,pk"`
//	    Posts []Post  `json:"posts"`  // One-to-many: User has many Posts
//	}
//
//	type Post struct {
//	    ID     int  `json:"id" db:"id,pk"`
//	    UserID int  `json:"user_id" db:"user_id,fk"`  // Foreign key
//	    User   *User `json:"user,omitempty"`           // Reference back
//	}
//
// ## Many-to-Many Relationship
//
//	type User struct {
//	    ID    int    `json:"id" db:"id,pk"`
//	    Roles []Role `json:"roles" db:"-"`  // Many-to-many via junction
//	}
//
//	type Role struct {
//	    ID    int    `json:"id" db:"id,pk"`
//	    Users []User `json:"users" db:"-"`  // Many-to-many via junction
//	}
//
//	// Junction table (detected automatically)
//	type UserRole struct {
//	    UserID int `json:"user_id" db:"user_id,pk,fk"`
//	    RoleID int `json:"role_id" db:"role_id,pk,fk"`
//	}
//
// ## Custom Annotations
//
//	// @model: User
//	// @table: users schema=public pk=id
//	// @http: GET /api/users
//	// @http: POST /api/users
//	// @policy: authenticated
//	// @policy: role=admin action=delete
//	type User struct {
//	    ID   int    `json:"id" db:"id,pk"`
//	    Name string `json:"name" validate:"required,min=3"`
//	}
//
// # Troubleshooting
//
// ## Parse Errors
//
// **Problem**: AST parsing fails with syntax errors
//
// **Solution**: Ensure model files have valid Go syntax. Run `go build` on
// the models directory to verify. Check for:
//   - Missing imports
//   - Undefined types
//   - Syntax errors
//
// ## Missing Structs
//
// **Problem**: Expected structs not found in parser output
//
// **Solution**: Verify:
//   - Structs are exported (capitalized names)
//   - Files are in configured models directory
//   - Files are not excluded by skip rules
//
// ## Incorrect Relationships
//
// **Problem**: Relationships not detected or incorrect
//
// **Solution**: Check:
//   - Field types match struct names exactly
//   - Foreign keys follow naming convention (StructNameID)
//   - Referenced structs are in same package
//
// ## Annotation Parse Failures
//
// **Problem**: Directive comments not parsed correctly
//
// **Solution**: Verify annotation format:
//   - Directives start with @
//   - Followed by name, colon, and value
//   - Properties use key=value format
//   - One directive per line
//
// # See Also
//
// Related documentation:
//
//   - [Core Package](../core/doc.go) - Module interface and lifecycle
//   - [Generator Module](../generator/doc.go) - Code generation using parser output
//   - [ARCHITECTURE.md](/Users/kousha/Sites/Local/GoMeta1/ARCHITECTURE.md) - System architecture
//   - [CLAUDE.md](/Users/kousha/Sites/Local/GoMeta1/CLAUDE.md) - Development patterns
//   - [MODULES.md](/Users/kousha/Sites/Local/GoMeta1/docs/TECHNICAL/MODULES.md) - Module system reference
//
// For more information about Go AST parsing:
//   - https://golang.org/pkg/go/ast/
//   - https://golang.org/pkg/go/parser/
//   - https://golang.org/pkg/go/token/
package parser
