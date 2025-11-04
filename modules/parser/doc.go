// Package parser provides Go source code parsing and metadata extraction for GoMeta.
//
// # Overview
//
// The parser module is a critical Phase 1 component that:
//   - Parses Go source files using go/ast and go/parser
//   - Extracts struct definitions and field metadata
//   - Processes model annotations (@model, @table, @http, @policy)
//   - Detects relationships between models
//   - Classifies field types (primitives, structs, slices, maps)
//   - Generates structured metadata for downstream modules
//
// # Module Interface
//
//	type Parser struct {
//	    // Configuration and state
//	}
//
//	func New() *Parser
//	func (p *Parser) Name() string                      // Returns "parser"
//	func (p *Parser) DependsOn() []string               // Returns []
//	func (p *Parser) Priority() core.ModulePriority     // Returns PriorityP0
//	func (p *Parser) Init(ctx *core.Context) error
//	func (p *Parser) Process(ctx *core.Context) error
//	func (p *Parser) Shutdown(ctx *core.Context) error
//
// # Parsing Pipeline
//
// ## 1. File Discovery
//
// Finds all .go files in the models directory:
//
//	files, err := parser.findGoFiles(ctx.Config.Paths.Models)
//
// ## 2. AST Parsing
//
// Parses each file into an Abstract Syntax Tree:
//
//	fset := token.NewFileSet()
//	node, err := goparser.ParseFile(fset, filename, nil, goparser.ParseComments)
//
// ## 3. Struct Extraction
//
// Identifies struct declarations:
//
//	ast.Inspect(node, func(n ast.Node) bool {
//	    switch x := n.(type) {
//	    case *ast.GenDecl:
//	        if x.Tok == token.TYPE {
//	            for _, spec := range x.Specs {
//	                if ts, ok := spec.(*ast.TypeSpec); ok {
//	                    if st, ok := ts.Type.(*ast.StructType); ok {
//	                        extractStruct(ts.Name.Name, st)
//	                    }
//	                }
//	            }
//	        }
//	    }
//	    return true
//	})
//
// ## 4. Annotation Processing
//
// Extracts directives from struct documentation:
//
//	// @model table=users generate=crud,api
//	// @http path=/users methods=GET,POST,PUT,DELETE
//	// @policy resource=user actions=read,write,delete
//	type User struct {
//	    ID   int    `json:"id"`
//	    Name string `json:"name"`
//	}
//
// ## 5. Field Analysis
//
// Extracts field metadata (name, type, tags, annotations):
//
//	type FieldMetadata struct {
//	    Name        string            // Field name
//	    Type        string            // Go type
//	    JSONTag     string            // json:"name"
//	    DBTag       string            // db:"column_name"
//	    Annotations map[string]string // Custom directives
//	    IsPointer   bool              // *Type
//	    IsSlice     bool              // []Type
//	    IsMap       bool              // map[K]V
//	}
//
// ## 6. Relationship Detection
//
// Identifies relationships between models:
//
//   - HasOne: Field type matches another struct
//   - HasMany: []Type where Type is another struct
//   - BelongsTo: Field with foreign key pattern (*FKTable)
//
// ## 7. Metadata Generation
//
// Creates structured representation:
//
//	type ModelMetadata struct {
//	    Name          string                   // Struct name
//	    Package       string                   // Package name
//	    File          string                   // Source file
//	    Table         string                   // Database table
//	    Fields        []FieldMetadata          // All fields
//	    Annotations   map[string]string        // Model-level directives
//	    Relationships []RelationshipMetadata   // Detected relations
//	}
//
// # Supported Annotations
//
// ## Model-Level Annotations
//
// ### @model
//
// Declares a struct as a GoMeta model:
//
//	// @model table=users generate=crud,api,test
//	type User struct { ... }
//
// Parameters:
//   - table: Database table name (default: snake_case struct name)
//   - generate: What to generate (crud, api, migration, test, admin)
//
// ### @table
//
// Database-specific configuration:
//
//	// @table name=users schema=public index=email,username
//	type User struct { ... }
//
// Parameters:
//   - name: Table name
//   - schema: Database schema
//   - index: Indexed columns (comma-separated)
//
// ### @http
//
// HTTP API configuration:
//
//	// @http path=/api/users methods=GET,POST,PUT,DELETE auth=required
//	type User struct { ... }
//
// Parameters:
//   - path: API endpoint path
//   - methods: Allowed HTTP methods
//   - auth: Authentication requirement (required, optional, none)
//
// ### @policy
//
// RBAC policy configuration:
//
//	// @policy resource=user actions=read,write,delete roles=admin,user
//	type User struct { ... }
//
// Parameters:
//   - resource: Policy resource identifier
//   - actions: Allowed actions
//   - roles: Roles with access
//
// ## Field-Level Annotations
//
// ### @primary
//
// Marks primary key field:
//
//	type User struct {
//	    ID int `json:"id" db:"id" @primary`
//	}
//
// ### @unique
//
// Enforces uniqueness constraint:
//
//	Email string `json:"email" @unique`
//
// ### @required
//
// Marks field as required:
//
//	Name string `json:"name" @required`
//
// ### @index
//
// Creates database index:
//
//	Username string `json:"username" @index`
//
// ### @relation
//
// Defines relationship:
//
//	// HasOne
//	Profile *Profile `json:"profile" @relation:"hasOne"`
//
//	// HasMany
//	Posts []Post `json:"posts" @relation:"hasMany"`
//
//	// BelongsTo
//	UserID int `json:"user_id" @relation:"belongsTo,user"`
//
// # Field Type Classification
//
// ## Primitives
//
//	int, int8, int16, int32, int64
//	uint, uint8, uint16, uint32, uint64
//	float32, float64
//	string, bool, byte, rune
//
// ## Time Types
//
//	time.Time
//	*time.Time
//
// ## Complex Types
//
//	[]Type        // Slice
//	map[K]V       // Map
//	*Type         // Pointer
//	StructName    // Custom struct
//
// ## Special Types
//
//	interface{}   // Any type
//	json.RawMessage  // Raw JSON
//
// # Relationship Detection
//
// ## Algorithm
//
//	func detectRelationships(models []ModelMetadata) {
//	    for _, model := range models {
//	        for _, field := range model.Fields {
//	            // HasOne: field type matches struct name
//	            if isStructType(field.Type) {
//	                addRelationship(model, "hasOne", field)
//	            }
//
//	            // HasMany: []StructType
//	            if field.IsSlice && isStructType(field.ElementType) {
//	                addRelationship(model, "hasMany", field)
//	            }
//
//	            // BelongsTo: field name ends with "ID" and matching struct exists
//	            if strings.HasSuffix(field.Name, "ID") {
//	                relatedModel := strings.TrimSuffix(field.Name, "ID")
//	                if modelExists(relatedModel) {
//	                    addRelationship(model, "belongsTo", field)
//	                }
//	            }
//	        }
//	    }
//	}
//
// ## Relationship Types
//
//	type RelationshipMetadata struct {
//	    Type         string  // "hasOne", "hasMany", "belongsTo"
//	    TargetModel  string  // Related model name
//	    ForeignKey   string  // Foreign key field name
//	    ThroughTable string  // For many-to-many (future)
//	}
//
// # Context Integration
//
// ## Input
//
// Parser reads configuration from context:
//
//	modelsPath := ctx.Config.Paths.Models
//
// ## Output
//
// Parser stores extracted metadata in context:
//
//	ctx.Set("parser.models", models)          // []ModelMetadata
//	ctx.Set("parser.count", len(models))      // int
//	ctx.Set("parser.files", processedFiles)   // []string
//
// ## Events
//
// Parser publishes events for downstream modules:
//
//	ctx.EventBus.Publish("parser.started", ParserEvent{
//	    Timestamp: time.Now(),
//	    Path:      modelsPath,
//	})
//
//	ctx.EventBus.Publish("parser.complete", ParserEvent{
//	    Timestamp:  time.Now(),
//	    ModelsCount: len(models),
//	    Models:     models,
//	})
//
// # Usage Example
//
//	// Create parser instance
//	parser := parser.New()
//
//	// Initialize
//	if err := parser.Init(ctx); err != nil {
//	    log.Fatal(err)
//	}
//
//	// Process models
//	if err := parser.Process(ctx); err != nil {
//	    log.Fatal(err)
//	}
//
//	// Retrieve results
//	models, ok := ctx.Get("parser.models")
//	if !ok {
//	    log.Fatal("parser output not found")
//	}
//
//	for _, model := range models.([]ModelMetadata) {
//	    fmt.Printf("Model: %s, Table: %s, Fields: %d\n",
//	        model.Name, model.Table, len(model.Fields))
//	}
//
// # Error Handling
//
// ## Parse Errors
//
//	if err := parser.Process(ctx); err != nil {
//	    var parseErr *ParseError
//	    if errors.As(err, &parseErr) {
//	        fmt.Printf("Parse error in %s:%d: %s\n",
//	            parseErr.File, parseErr.Line, parseErr.Message)
//	    }
//	}
//
// ## Validation Errors
//
//	// Invalid annotation syntax
//	// @model table=   // Missing value
//
//	// Unsupported field type
//	// UnsupportedField chan int // Channels not supported
//
// # Performance Considerations
//
// ## Caching
//
// Parser caches AST nodes to avoid re-parsing:
//
//	cache := make(map[string]*ast.File)
//	if cached, ok := cache[filename]; ok {
//	    return cached
//	}
//
// ## Parallel Processing
//
// Files can be parsed concurrently:
//
//	var wg sync.WaitGroup
//	for _, file := range files {
//	    wg.Add(1)
//	    go func(f string) {
//	        defer wg.Done()
//	        parseFile(f)
//	    }(file)
//	}
//	wg.Wait()
//
// ## Memory Efficiency
//
// AST nodes are freed after metadata extraction:
//
//	models := extractModels(node)
//	node = nil  // Allow GC
//
// # Testing
//
// ## Unit Tests
//
//	func TestParseSimpleStruct(t *testing.T) {
//	    source := `
//	    // @model table=users
//	    type User struct {
//	        ID   int    ` + "`json:\"id\"`" + `
//	        Name string ` + "`json:\"name\"`" + `
//	    }
//	    `
//
//	    models, err := parser.ParseString(source)
//	    if err != nil {
//	        t.Fatal(err)
//	    }
//
//	    if len(models) != 1 {
//	        t.Errorf("expected 1 model, got %d", len(models))
//	    }
//
//	    if models[0].Table != "users" {
//	        t.Errorf("expected table 'users', got '%s'", models[0].Table)
//	    }
//	}
//
// ## Integration Tests
//
//	func TestParserModule(t *testing.T) {
//	    cfg := core.DefaultConfig()
//	    cfg.Paths.Models = "testdata/models"
//	    ctx := core.NewContext(cfg, logger)
//
//	    parser := New()
//	    if err := parser.Init(ctx); err != nil {
//	        t.Fatal(err)
//	    }
//
//	    if err := parser.Process(ctx); err != nil {
//	        t.Fatal(err)
//	    }
//
//	    models, ok := ctx.Get("parser.models")
//	    if !ok {
//	        t.Fatal("parser.models not found in context")
//	    }
//
//	    if len(models.([]ModelMetadata)) == 0 {
//	        t.Error("expected at least one model")
//	    }
//	}
//
// # See Also
//
//   - go/ast - Abstract Syntax Tree package
//   - go/parser - Go source parser
//   - modules/generator - Uses parser output for code generation
//   - core.Module - Module interface implementation
//
// # Related Documentation
//
//   - MODEL_SPEC.md - Complete annotation reference
//   - docs/MODULE_API.md - Parser API specification
//   - ARCHITECTURE.md - Parser in pipeline architecture
//   - CLAUDE.md - Parser development patterns
package parser
