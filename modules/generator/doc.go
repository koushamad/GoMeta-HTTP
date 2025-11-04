// Package generator provides template-based code generation for GoMeta.
//
// # Overview
//
// The generator module is a Phase 1 component that transforms parsed model metadata
// into production-ready Go code. It supports multiple generation targets including:
//   - Database models with GORM/SQL tags
//   - HTTP handlers (CRUD operations)
//   - Service layer (business logic)
//   - Database migrations (up/down)
//   - Repository pattern implementations
//   - Data Transfer Objects (DTOs)
//   - Input validators
//   - Test files
//
// # Module Interface
//
//	type Generator struct {
//	    templates *template.Template
//	    config    *GeneratorConfig
//	}
//
//	func New() *Generator
//	func (g *Generator) Name() string                      // Returns "generator"
//	func (g *Generator) DependsOn() []string               // Returns []string{"parser"}
//	func (g *Generator) Priority() core.ModulePriority     // Returns PriorityP1
//	func (g *Generator) Init(ctx *core.Context) error
//	func (g *Generator) Process(ctx *core.Context) error
//	func (g *Generator) Shutdown(ctx *core.Context) error
//
// # Generation Pipeline
//
// ## 1. Metadata Retrieval
//
// Get parsed models from context:
//
//	models, ok := ctx.Get("parser.models")
//	if !ok {
//	    return fmt.Errorf("parser output not found")
//	}
//
// ## 2. Template Loading
//
// Load generation templates:
//
//	tmpl, err := template.ParseGlob(ctx.Config.Paths.Templates + "/*.tmpl")
//	if err != nil {
//	    return fmt.Errorf("template loading failed: %w", err)
//	}
//
// ## 3. Code Generation
//
// Generate code for each model and target:
//
//	for _, model := range models {
//	    for _, target := range g.getTargets(model) {
//	        output, err := g.generate(model, target)
//	        if err != nil {
//	            return err
//	        }
//	        g.writeFile(output, target)
//	    }
//	}
//
// ## 4. Code Formatting
//
// Format generated Go code:
//
//	formatted, err := format.Source([]byte(generated))
//	if err != nil {
//	    return fmt.Errorf("code formatting failed: %w", err)
//	}
//
// ## 5. File Writing
//
// Write to output directory:
//
//	outPath := filepath.Join(ctx.Config.Paths.Generated, filename)
//	err := os.WriteFile(outPath, formatted, 0644)
//
// # Generation Targets
//
// ## 1. Model Generation
//
// Generates database model structs:
//
// Input:
//
//	// @model table=users
//	type User struct {
//	    ID   int    `json:"id"`
//	    Name string `json:"name"`
//	}
//
// Output (generated/models/user.go):
//
//	package models
//
//	import (
//	    "time"
//	    "gorm.io/gorm"
//	)
//
//	type User struct {
//	    ID        uint           `gorm:"primarykey" json:"id"`
//	    Name      string         `gorm:"column:name" json:"name"`
//	    CreatedAt time.Time      `json:"created_at"`
//	    UpdatedAt time.Time      `json:"updated_at"`
//	    DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
//	}
//
//	func (User) TableName() string {
//	    return "users"
//	}
//
// ## 2. Handler Generation
//
// Generates HTTP CRUD handlers:
//
// Output (generated/handlers/user_handler.go):
//
//	package handlers
//
//	import (
//	    "github.com/gin-gonic/gin"
//	    "myapp/models"
//	    "myapp/services"
//	)
//
//	type UserHandler struct {
//	    service *services.UserService
//	}
//
//	func NewUserHandler(svc *services.UserService) *UserHandler {
//	    return &UserHandler{service: svc}
//	}
//
//	// Create creates a new user
//	func (h *UserHandler) Create(c *gin.Context) {
//	    var user models.User
//	    if err := c.ShouldBindJSON(&user); err != nil {
//	        c.JSON(400, gin.H{"error": err.Error()})
//	        return
//	    }
//
//	    if err := h.service.Create(&user); err != nil {
//	        c.JSON(500, gin.H{"error": err.Error()})
//	        return
//	    }
//
//	    c.JSON(201, user)
//	}
//
//	// GetByID retrieves a user by ID
//	func (h *UserHandler) GetByID(c *gin.Context) { ... }
//
//	// Update updates a user
//	func (h *UserHandler) Update(c *gin.Context) { ... }
//
//	// Delete deletes a user
//	func (h *UserHandler) Delete(c *gin.Context) { ... }
//
//	// List lists all users with pagination
//	func (h *UserHandler) List(c *gin.Context) { ... }
//
// ## 3. Service Generation
//
// Generates business logic layer:
//
// Output (generated/services/user_service.go):
//
//	package services
//
//	import (
//	    "myapp/models"
//	    "myapp/repositories"
//	)
//
//	type UserService struct {
//	    repo *repositories.UserRepository
//	}
//
//	func NewUserService(repo *repositories.UserRepository) *UserService {
//	    return &UserService{repo: repo}
//	}
//
//	func (s *UserService) Create(user *models.User) error {
//	    // Validation
//	    if user.Name == "" {
//	        return fmt.Errorf("name is required")
//	    }
//
//	    // Business logic
//	    return s.repo.Create(user)
//	}
//
//	func (s *UserService) GetByID(id uint) (*models.User, error) { ... }
//	func (s *UserService) Update(user *models.User) error { ... }
//	func (s *UserService) Delete(id uint) error { ... }
//	func (s *UserService) List(page, pageSize int) ([]*models.User, error) { ... }
//
// ## 4. Migration Generation
//
// Generates database migrations:
//
// Output (generated/migrations/20250101_create_users.up.sql):
//
//	CREATE TABLE users (
//	    id SERIAL PRIMARY KEY,
//	    name VARCHAR(255) NOT NULL,
//	    email VARCHAR(255) UNIQUE NOT NULL,
//	    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
//	    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
//	    deleted_at TIMESTAMP
//	);
//
//	CREATE INDEX idx_users_deleted_at ON users(deleted_at);
//
// Output (generated/migrations/20250101_create_users.down.sql):
//
//	DROP TABLE IF EXISTS users;
//
// ## 5. Repository Generation
//
// Generates data access layer:
//
// Output (generated/repositories/user_repository.go):
//
//	package repositories
//
//	import (
//	    "gorm.io/gorm"
//	    "myapp/models"
//	)
//
//	type UserRepository struct {
//	    db *gorm.DB
//	}
//
//	func NewUserRepository(db *gorm.DB) *UserRepository {
//	    return &UserRepository{db: db}
//	}
//
//	func (r *UserRepository) Create(user *models.User) error {
//	    return r.db.Create(user).Error
//	}
//
//	func (r *UserRepository) FindByID(id uint) (*models.User, error) {
//	    var user models.User
//	    err := r.db.First(&user, id).Error
//	    return &user, err
//	}
//
//	// Additional CRUD methods...
//
// ## 6. Validator Generation
//
// Generates input validation:
//
// Output (generated/validators/user_validator.go):
//
//	package validators
//
//	import "github.com/go-playground/validator/v10"
//
//	type UserValidator struct {
//	    validate *validator.Validate
//	}
//
//	func NewUserValidator() *UserValidator {
//	    return &UserValidator{validate: validator.New()}
//	}
//
//	func (v *UserValidator) ValidateCreate(input *CreateUserInput) error {
//	    return v.validate.Struct(input)
//	}
//
// ## 7. DTO Generation
//
// Generates Data Transfer Objects:
//
// Output (generated/dtos/user_dto.go):
//
//	package dtos
//
//	type CreateUserInput struct {
//	    Name  string `json:"name" validate:"required,min=1,max=100"`
//	    Email string `json:"email" validate:"required,email"`
//	}
//
//	type UpdateUserInput struct {
//	    Name  *string `json:"name,omitempty" validate:"omitempty,min=1,max=100"`
//	    Email *string `json:"email,omitempty" validate:"omitempty,email"`
//	}
//
//	type UserResponse struct {
//	    ID    uint   `json:"id"`
//	    Name  string `json:"name"`
//	    Email string `json:"email"`
//	}
//
// ## 8. Test Generation
//
// Generates unit tests:
//
// Output (generated/handlers/user_handler_test.go):
//
//	package handlers
//
//	import (
//	    "testing"
//	    "github.com/stretchr/testify/assert"
//	)
//
//	func TestUserHandler_Create(t *testing.T) {
//	    // Setup
//	    handler := NewUserHandler(mockService)
//
//	    // Test cases
//	    tests := []struct {
//	        name    string
//	        input   interface{}
//	        want    int
//	    }{
//	        {"valid input", validUser, 201},
//	        {"invalid input", invalidUser, 400},
//	    }
//
//	    for _, tt := range tests {
//	        t.Run(tt.name, func(t *testing.T) {
//	            // Test implementation
//	        })
//	    }
//	}
//
// # Template System
//
// ## Template Structure
//
//	templates/
//	├── model.tmpl           # Database model
//	├── handler.tmpl         # HTTP handlers
//	├── service.tmpl         # Business logic
//	├── repository.tmpl      # Data access
//	├── migration_up.tmpl    # Migration up
//	├── migration_down.tmpl  # Migration down
//	├── validator.tmpl       # Validation
//	├── dto.tmpl             # DTOs
//	└── test.tmpl            # Tests
//
// ## Template Functions
//
// Custom functions available in templates:
//
//	{{ .Model.Name | toLower }}           // user
//	{{ .Model.Name | toSnake }}           // user_model
//	{{ .Model.Name | toCamel }}           // UserModel
//	{{ .Model.Name | toPlural }}          // users
//	{{ .Field.Type | toGoType }}          // string, int, *User
//	{{ .Field | isPrimitive }}            // true/false
//	{{ .Field | isPointer }}              // true/false
//	{{ .Model.Fields | filterRequired }}  // Only required fields
//
// ## Template Example
//
// model.tmpl:
//
//	package models
//
//	import (
//	    "time"
//	    {{- if .Model.HasTimestamps }}
//	    "gorm.io/gorm"
//	    {{- end }}
//	)
//
//	// {{ .Model.Name }} represents {{ .Model.Table }} table
//	type {{ .Model.Name }} struct {
//	    {{- range .Model.Fields }}
//	    {{ .Name }} {{ .Type }} `{{ .Tags }}`
//	    {{- end }}
//	    {{- if .Model.HasTimestamps }}
//	    CreatedAt time.Time
//	    UpdatedAt time.Time
//	    DeletedAt gorm.DeletedAt `gorm:"index"`
//	    {{- end }}
//	}
//
//	func ({{ .Model.Name }}) TableName() string {
//	    return "{{ .Model.Table }}"
//	}
//
// # Code Formatting
//
// ## gofmt Integration
//
//	import "go/format"
//
//	func formatCode(source string) (string, error) {
//	    formatted, err := format.Source([]byte(source))
//	    if err != nil {
//	        return "", fmt.Errorf("formatting failed: %w", err)
//	    }
//	    return string(formatted), nil
//	}
//
// ## goimports Integration
//
//	import "golang.org/x/tools/imports"
//
//	func formatWithImports(source string) (string, error) {
//	    formatted, err := imports.Process("", []byte(source), nil)
//	    if err != nil {
//	        return "", fmt.Errorf("import formatting failed: %w", err)
//	    }
//	    return string(formatted), nil
//	}
//
// # Context Integration
//
// ## Input
//
//	models, ok := ctx.Get("parser.models")
//	if !ok {
//	    return fmt.Errorf("parser output required")
//	}
//
//	config := ctx.Config
//	templatesPath := config.Paths.Templates
//	outputPath := config.Paths.Generated
//
// ## Output
//
//	ctx.Set("generator.files", generatedFiles)    // []string
//	ctx.Set("generator.count", len(generatedFiles))  // int
//	ctx.Set("generator.targets", targets)         // []string
//
// ## Events
//
//	ctx.EventBus.Publish("generator.started", GeneratorEvent{
//	    Timestamp:   time.Now(),
//	    ModelsCount: len(models),
//	})
//
//	ctx.EventBus.Publish("generator.file_created", FileEvent{
//	    Path:   filename,
//	    Target: targetName,
//	    Size:   len(content),
//	})
//
//	ctx.EventBus.Publish("generator.complete", GeneratorEvent{
//	    Timestamp:    time.Now(),
//	    FilesCreated: len(files),
//	    Targets:      targets,
//	})
//
// # Configuration
//
//	type GeneratorConfig struct {
//	    Targets       []string          // What to generate
//	    OutputPath    string            // Output directory
//	    TemplatesPath string            // Templates directory
//	    Format        bool              // Run gofmt
//	    FixImports    bool              // Run goimports
//	    Overwrite     bool              // Overwrite existing files
//	    FileMode      os.FileMode       // File permissions
//	}
//
// # Error Handling
//
//	if err := generator.Process(ctx); err != nil {
//	    var genErr *GenerationError
//	    if errors.As(err, &genErr) {
//	        fmt.Printf("Generation failed for %s: %s\n",
//	            genErr.Target, genErr.Message)
//	    }
//	}
//
// # Testing
//
//	func TestGenerateModel(t *testing.T) {
//	    model := &ModelMetadata{
//	        Name:  "User",
//	        Table: "users",
//	        Fields: []FieldMetadata{
//	            {Name: "ID", Type: "int"},
//	            {Name: "Name", Type: "string"},
//	        },
//	    }
//
//	    output, err := generator.GenerateModel(model)
//	    if err != nil {
//	        t.Fatal(err)
//	    }
//
//	    if !strings.Contains(output, "type User struct") {
//	        t.Error("expected struct definition")
//	    }
//	}
//
// # See Also
//
//   - text/template - Go template package
//   - go/format - Code formatting
//   - modules/parser - Provides input metadata
//   - modules/builder - Compiles generated code
//
// # Related Documentation
//
//   - docs/MODULE_API.md - Generator API specification
//   - ARCHITECTURE.md - Generator in pipeline
//   - CLAUDE.md - Generation patterns
package generator
