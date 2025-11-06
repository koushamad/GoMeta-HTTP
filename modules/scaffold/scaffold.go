package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
)

// ScaffoldConfig holds the configuration for project scaffolding
type ScaffoldConfig struct {
	ProjectName string
	ModuleName  string
	OutputDir   string
	ServerPort  int
	ServerHost  string
	DBDialect   string // Database dialect: sqlite, postgres, mysql
}

// Scaffolder creates new project structures
type Scaffolder struct {
	config *ScaffoldConfig
}

// New creates a new scaffolder
func New() *Scaffolder {
	return &Scaffolder{}
}

// InitProject initializes a new project with the required structure
func (s *Scaffolder) InitProject(config *ScaffoldConfig) error {
	s.config = config

	// Set defaults
	if config.DBDialect == "" {
		config.DBDialect = "sqlite3"
	}

	// Get directory structure (always use iraven/DDD structure)
	dirs := s.getDirectoryStructure()

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Generate files
	if err := s.generateGoMod(); err != nil {
		return err
	}

	if err := s.generateGoMetaYAML(); err != nil {
		return err
	}

	// NOTE: No longer generating app-specific files (main.go, provider, CLI)
	// Users must run 'gometa create <app-name>' to create applications

	// Generate shared library files
	if err := s.generateLogger(); err != nil {
		return err
	}

	if err := s.generateDatabase(); err != nil {
		return err
	}

	if err := s.generateGitignore(); err != nil {
		return err
	}

	if err := s.generateREADME(); err != nil {
		return err
	}

	if err := s.generateQuickStart(); err != nil {
		return err
	}

	return nil
}

// generateGoMod creates the go.mod file
func (s *Scaffolder) generateGoMod() error {
	content := fmt.Sprintf(`module %s

go 1.21

require (
	github.com/labstack/echo/v4 v4.13.4
	github.com/mattn/go-sqlite3 v1.14.22
	gopkg.in/yaml.v3 v3.0.1
)
`, s.config.ModuleName)

	path := filepath.Join(s.config.OutputDir, "go.mod")
	return os.WriteFile(path, []byte(content), 0644)
}

// generateGoMetaYAML creates the gometa.yaml configuration file
func (s *Scaffolder) generateGoMetaYAML() error {
	content := fmt.Sprintf(`version: "1.0"

project:
  name: "%s"
  module: "%s"
  root: "."

# Applications in this project
# Use 'gometa create <app-name>' to add new applications
apps: []

server:
  port: %d
  host: "%s"

paths:
  models: "%s"
  generated: "%s"
  templates: "./templates"
  plugins: "./plugins"

modules:
  parser:
    enabled: true
    config:
      exclude:
        - "*_test.go"
        - "*.pb.go"

  generator:
    enabled: true
    config:
      format: true
      overwrite: true
      db_dialect: "%s"
      migrations_path: "%s"

  builder:
    enabled: true
    config:
      output_binary: "./bin/%s"
      main_package_path: "."

logging:
  level: "info"
  format: "text"
  output: "stdout"

plugins:
  enabled: false
  autoload: false

database:
  dialect: "%s"
`, s.config.ProjectName, s.config.ModuleName, s.config.ServerPort, s.config.ServerHost,
		s.getModelsPath(), s.getGeneratedPath(), s.config.DBDialect, s.getMigrationsPath(), s.config.ProjectName, s.config.DBDialect)

	path := filepath.Join(s.config.OutputDir, "gometa.yaml")
	return os.WriteFile(path, []byte(content), 0644)
}

// generateLogger creates the logger library
func (s *Scaffolder) generateLogger() error {
	content := `package logger

import (
	"log"
	"os"
)

// Logger provides logging functionality
type Logger struct {
	logger *log.Logger
}

// New creates a new logger instance
func New() *Logger {
	return &Logger{
		logger: log.New(os.Stdout, "", log.LstdFlags),
	}
}

// Info logs an informational message
func (l *Logger) Info(message string) {
	l.logger.Printf("[INFO] %s", message)
}

// Infof logs a formatted informational message
func (l *Logger) Infof(format string, args ...interface{}) {
	l.logger.Printf("[INFO] "+format, args...)
}

// Error logs an error message
func (l *Logger) Error(message string) {
	l.logger.Printf("[ERROR] %s", message)
}

// Errorf logs a formatted error message
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.logger.Printf("[ERROR] "+format, args...)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(message string) {
	l.logger.Fatalf("[FATAL] %s", message)
}

// Fatalf logs a formatted fatal message and exits
func (l *Logger) Fatalf(format string, args ...interface{}) {
	l.logger.Fatalf("[FATAL] "+format, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(message string) {
	l.logger.Printf("[WARN] %s", message)
}

// Warnf logs a formatted warning message
func (l *Logger) Warnf(format string, args ...interface{}) {
	l.logger.Printf("[WARN] "+format, args...)
}

// Debug logs a debug message
func (l *Logger) Debug(message string) {
	l.logger.Printf("[DEBUG] %s", message)
}

// Debugf logs a formatted debug message
func (l *Logger) Debugf(format string, args ...interface{}) {
	l.logger.Printf("[DEBUG] "+format, args...)
}
`

	loggerPath := filepath.Join(s.config.OutputDir, "app", "lib", "logger", "logger.go")
	return os.WriteFile(loggerPath, []byte(content), 0644)
}

// generateDatabase creates the database library
func (s *Scaffolder) generateDatabase() error {
	content := fmt.Sprintf(`package database

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// Init initializes the database connection
func Init() error {
	dialect := os.Getenv("DB_DIALECT")
	if dialect == "" {
		dialect = "sqlite3"
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		// Default DSN for development
		dsn = "./database/%s.db"
	}

	var err error
	DB, err = sql.Open(dialect, dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %%w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %%w", err)
	}

	return nil
}

// Close closes the database connection
func Close() {
	if DB != nil {
		DB.Close()
	}
}
`, s.config.DBDialect, s.config.ProjectName)

	dbPath := filepath.Join(s.config.OutputDir, "app", "lib", "database", "database.go")
	return os.WriteFile(dbPath, []byte(content), 0644)
}

// generateMainGo creates the initial main.go file
func (s *Scaffolder) generateMainGo() error {
	// For iraven layout, main.go goes in cmd/{projectName}/
	path := filepath.Join(s.config.OutputDir, "cmd", s.config.ProjectName, "main.go")
	content := fmt.Sprintf(`package main

import (
	"os"

	"%s/app/lib/cli"
	"%s/app/lib/log"
	"%s/cmd/%s/provider"
)

func main() {
	// Initialize the application
	cleanup := provider.Initialize()
	defer cleanup()

	// Execute the CLI
	if err := cli.RootCmd.Execute(); err != nil {
		log.Errorf("Main", "CLI execution failed | %%v", err)
		os.Exit(1)
	}
}
`, s.config.ModuleName, s.config.ModuleName, s.config.ModuleName, s.config.ProjectName)

	return os.WriteFile(path, []byte(content), 0644)
}

// generateExampleModel creates an example model file (not currently used - keeping for reference)
func (s *Scaffolder) generateExampleModel() error {
	content := `package model

// User represents a user in the system
// @gometa:model table=users
type User struct {
	ID        int64  ` + "`json:\"id\" db:\"id\"`" + `
	Username  string ` + "`json:\"username\" db:\"username\"`" + `
	Email     string ` + "`json:\"email\" db:\"email\"`" + `
	Password  string ` + "`json:\"-\" db:\"password\"`" + `
	CreatedAt string ` + "`json:\"created_at\" db:\"created_at\"`" + `
	UpdatedAt string ` + "`json:\"updated_at\" db:\"updated_at\"`" + `
}
`

	modelPath := filepath.Join(s.config.OutputDir, "app", "pkg", "model", "user.go")
	return os.WriteFile(modelPath, []byte(content), 0644)
}

// generateGitignore creates a .gitignore file
func (s *Scaffolder) generateGitignore() error {
	content := `# Binaries
/bin/
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary
*.test

# Generated files
/generated/

# Output
*.out

# Dependency directories
/vendor/

# Go workspace file
go.work

# IDE
.idea/
.vscode/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db
`

	path := filepath.Join(s.config.OutputDir, ".gitignore")
	return os.WriteFile(path, []byte(content), 0644)
}

// generateIravenProvider creates the provider initialization file
func (s *Scaffolder) generateIravenProvider() error {
	content := fmt.Sprintf(`package provider

import (
	"fmt"

	"%s/app/lib/database"
	"%s/app/lib/log"
)

// Initialize sets up the application dependencies
func Initialize() func() {
	// Initialize logger
	log.Info("Provider", "Initializing application...")

	// Initialize database
	if err := database.Init(); err != nil {
		log.Fatalf("Provider", "Failed to initialize database: %%v", err)
	}

	// TODO: Initialize other dependencies (Redis, Message Queue, etc.)

	log.Info("Provider", "Application initialized successfully")

	// Return cleanup function
	return func() {
		log.Info("Provider", "Cleaning up resources...")
		database.Close()
	}
}
`, s.config.ModuleName, s.config.ModuleName)

	path := filepath.Join(s.config.OutputDir, "cmd", s.config.ProjectName, "provider", "provider.go")
	return os.WriteFile(path, []byte(content), 0644)
}

// generateIravenCLI creates the CLI command structure
func (s *Scaffolder) generateIravenCLI() error {
	content := fmt.Sprintf(`package cli

import (
	"github.com/spf13/cobra"
)

// RootCmd is the root command for the CLI
var RootCmd = &cobra.Command{
	Use:   "%s",
	Short: "%s - API Server",
	Long:  "%s is a RESTful API server built with GoMeta",
}

func init() {
	// Add subcommands here
	RootCmd.AddCommand(serveCmd)
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the HTTP server",
	RunE: func(cmd *cobra.Command, args []string) error {
		port, _ := cmd.Flags().GetInt("port")
		// TODO: Implement server startup
		println("Starting server on port:", port)
		return nil
	},
}

func init() {
	serveCmd.Flags().IntP("port", "p", %d, "Server port")
}
`, s.config.ProjectName, s.config.ProjectName, s.config.ProjectName, s.config.ServerPort)

	cliPath := filepath.Join(s.config.OutputDir, "app", "lib", "cli", "cli.go")
	if err := os.WriteFile(cliPath, []byte(content), 0644); err != nil {
		return err
	}

	// Generate log package
	logContent := `package log

import (
	"fmt"
	"log"
)

// Info logs an informational message
func Info(module, message string) {
	log.Printf("[INFO] [%s] %s", module, message)
}

// Errorf logs an error message with formatting
func Errorf(module, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("[ERROR] [%s] %s", module, msg)
}

// Fatalf logs a fatal error and exits
func Fatalf(module, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Fatalf("[FATAL] [%s] %s", module, msg)
}
`
	logPath := filepath.Join(s.config.OutputDir, "app", "lib", "log", "log.go")
	if err := os.WriteFile(logPath, []byte(logContent), 0644); err != nil {
		return err
	}

	// Generate database package
	dbContent := fmt.Sprintf(`package database

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// Init initializes the database connection
func Init() error {
	var err error
	// TODO: Load connection string from config
	DB, err = sql.Open("%s", "./database/%s.db")
	if err != nil {
		return fmt.Errorf("failed to open database: %%w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %%w", err)
	}

	return nil
}

// Close closes the database connection
func Close() {
	if DB != nil {
		DB.Close()
	}
}
`, s.config.DBDialect, s.config.ProjectName)

	dbPath := filepath.Join(s.config.OutputDir, "app", "lib", "database", "database.go")
	return os.WriteFile(dbPath, []byte(dbContent), 0644)
}

// getDirectoryStructure returns the directory structure (always use iraven/DDD structure)
func (s *Scaffolder) getDirectoryStructure() []string {
	// Pure project structure without any app-specific folders
	return []string{
		// app folder structure
		filepath.Join(s.config.OutputDir, "app", "config"),

		// Domain folder - will be populated with generated domains based on models
		filepath.Join(s.config.OutputDir, "app", "domain"),

		// Pkg folders - shared packages and libraries
		filepath.Join(s.config.OutputDir, "app", "pkg", "provider"),
		filepath.Join(s.config.OutputDir, "app", "pkg", "database"),
		filepath.Join(s.config.OutputDir, "app", "pkg", "kernel"),
		filepath.Join(s.config.OutputDir, "app", "pkg", "logger"),
		filepath.Join(s.config.OutputDir, "app", "pkg", "middleware"),
		filepath.Join(s.config.OutputDir, "app", "pkg", "util"),

		// Tests folder
		filepath.Join(s.config.OutputDir, "app", "tests", "unit"),
		filepath.Join(s.config.OutputDir, "app", "tests", "integration"),
		filepath.Join(s.config.OutputDir, "app", "tests", "e2e"),

		// cmd folder (apps will be created here with 'gometa create')
		filepath.Join(s.config.OutputDir, "cmd"),

		// database folder structure
		filepath.Join(s.config.OutputDir, "database", "migrations"),
		filepath.Join(s.config.OutputDir, "database", "seeds"),
		filepath.Join(s.config.OutputDir, "database", "backups"),

		// other folders
		filepath.Join(s.config.OutputDir, "bin"),
		filepath.Join(s.config.OutputDir, "logs"),
		filepath.Join(s.config.OutputDir, "public"),
		filepath.Join(s.config.OutputDir, "storage"),
		filepath.Join(s.config.OutputDir, "scripts"),
		filepath.Join(s.config.OutputDir, "templates"),
		filepath.Join(s.config.OutputDir, "plugins"),
	}
}

// getModelsPath returns the models directory path
func (s *Scaffolder) getModelsPath() string {
	// Models are now inside domain directories, not in a centralized pkg/model
	return "./app/domain"
}

// getGeneratedPath returns the generated directory path (DDD structure)
func (s *Scaffolder) getGeneratedPath() string {
	// For DDD, generated code goes to domain/<entity>/
	return "./app/domain"
}

// getMigrationsPath returns the migrations directory path
func (s *Scaffolder) getMigrationsPath() string {
	// Path relative to OutputDir (./app/domain) back to project root
	return "../../database/migrations"
}

// generateREADME creates a README file with instructions
func (s *Scaffolder) generateREADME() error {
	content := fmt.Sprintf(`# %s

Generated by GoMeta HTTP Framework - Multi-App Architecture

## Quick Start

### 1. Install Dependencies
` + "```bash" + `
cd %s
go mod tidy
` + "```" + `

### 2. Create Your First Application
` + "```bash" + `
gometa create api
` + "```" + `
This creates a new application in ` + "`cmd/api/`" + ` with its provider and main.go

### 3. Create Models
` + "```bash" + `
gometa make model User
` + "```" + `
If you have multiple apps, you'll be prompted to select which app this model belongs to.

Edit the generated model in ` + "`app/pkg/model/user.go`" + ` and add your fields:
` + "```go" + `
// User represents a user entity
// @gometa:model table=users app=api
type User struct {
    ID        int64  ` + "`json:\"id\" db:\"id\"`" + `
    Name      string ` + "`json:\"name\" db:\"name\"`" + `
    Email     string ` + "`json:\"email\" db:\"email\"`" + `
    CreatedAt string ` + "`json:\"created_at\" db:\"created_at\"`" + `
    UpdatedAt string ` + "`json:\"updated_at\" db:\"updated_at\"`" + `
}
` + "```" + `

### 4. Generate RESTful API Code
` + "```bash" + `
gometa compile
` + "```" + `
This generates all handlers, services, repositories, DTOs, validators, and migrations.

### 5. Run Your Application
` + "```bash" + `
./bin/api serve
` + "```" + `

## Multi-App Support

You can have multiple applications in one project:
` + "```bash" + `
gometa create api      # Creates API application
gometa create admin    # Creates Admin application
gometa create worker   # Creates Worker application
` + "```" + `

Each app has its own:
- Entry point in ` + "`cmd/{app-name}/main.go`" + `
- Provider in ` + "`cmd/{app-name}/provider/provider.go`" + `
- Binary output in ` + "`bin/{app-name}`" + `

## Commands

### Project Commands
- ` + "`gometa init <project-name>`" + ` - Initialize new project
- ` + "`gometa create <app-name>`" + ` - Create new application

### Development Commands
- ` + "`gometa make model <Name>`" + ` - Create new model
- ` + "`gometa make handler <Name>`" + ` - Create handler
- ` + "`gometa make service <Name>`" + ` - Create service
- ` + "`gometa make repository <Name>`" + ` - Create repository
- ` + "`gometa compile`" + ` - Generate all RESTful API code

## Project Structure

` + "```" + `
%s/
├── app/
│   ├── domain/          # Generated domain code (DDD structure)
│   │   ├── user/        # User domain (one per model)
│   │   │   ├── user_handler.go      # HTTP handlers
│   │   │   ├── user_service.go      # Business logic
│   │   │   ├── user_repository.go   # Database access
│   │   │   ├── user_dto.go          # Data transfer objects
│   │   │   ├── user_validator.go    # Input validation
│   │   │   ├── user_model.go        # Domain model
│   │   │   └── user_test.go         # Unit tests
│   │   └── product/     # Product domain
│   │       ├── product_handler.go
│   │       ├── product_service.go
│   │       ├── product_repository.go
│   │       ├── product_dto.go
│   │       ├── product_validator.go
│   │       ├── product_model.go
│   │       └── product_test.go
│   ├── lib/             # Shared libraries
│   │   ├── database/    # Database connection
│   │   ├── logger/      # Logging utilities
│   │   └── middleware/  # HTTP middleware
│   ├── pkg/             # Shared packages
│   │   ├── model/       # Your model definitions
│   │   └── util/        # Utility functions
│   └── tests/           # Test files
├── cmd/                 # Applications
│   ├── api/             # API application
│   │   ├── main.go
│   │   └── provider/
│   ├── admin/           # Admin application
│   └── worker/          # Worker application
├── database/
│   ├── migrations/      # SQL migrations
│   └── seeds/           # Seed data
└── gometa.yaml          # Configuration
` + "```" + `

## Configuration

Edit ` + "`gometa.yaml`" + ` to configure:
- Database dialect (sqlite, postgres, mysql)
- Server settings
- Code generation options
- Application list

## Documentation

For more information, visit: https://github.com/kousha/gometa
`, s.config.ProjectName, s.config.ProjectName, s.config.ProjectName)

	path := filepath.Join(s.config.OutputDir, "README.md")
	return os.WriteFile(path, []byte(content), 0644)
}

// generateQuickStart creates a detailed quick start guide
func (s *Scaffolder) generateQuickStart() error {
	content := fmt.Sprintf(`# %s - Quick Start Guide

Welcome to your new GoMeta project! This guide will help you build your first RESTful API in minutes.

---

## 🎯 What You Have

Your project is initialized with:
- ✅ Echo Framework v4 integration
- ✅ Database setup (%s)
- ✅ Logger and middleware utilities
- ✅ Multi-app architecture support
- ✅ Automatic code generation

---

## 📋 Prerequisites Completed

- ✅ Project structure created
- ✅ Go modules initialized (` + "`%s`" + `)
- ✅ Configuration file (` + "`gometa.yaml`" + `)

---

## 🚀 Quick Start (5 Steps)

### Step 1: Install Dependencies

` + "```bash" + `
go mod tidy
` + "```" + `

This downloads Echo Framework and database drivers.

---

### Step 2: Create Your First Application

` + "```bash" + `
gometa create api --description "REST API"
` + "```" + `

**Output:**
` + "```" + `
✓ Application 'api' created successfully!

Application structure:
  cmd/api/main.go
  cmd/api/provider/provider.go
` + "```" + `

This creates:
- ` + "`cmd/api/main.go`" + ` - Application entry point
- ` + "`cmd/api/provider/provider.go`" + ` - Echo server with middleware

---

### Step 3: Create Your First Model

` + "```bash" + `
gometa make model User
` + "```" + `

**Interactive prompts:**
` + "```" + `
✓ Using application: api

📋 Let's add fields to your model
Enter field name (or press Enter to finish): name
Enter field name (or press Enter to finish): email
Enter field name (or press Enter to finish): [press Enter]

✓ Created model: app/pkg/model/user.go
` + "```" + `

**Generated model** (` + "`app/pkg/model/user.go`" + `):
` + "```go" + `
package model

// User represents a user entity
// @gometa:model table=users app=api
type User struct {
    // @gometa:api readonly=true
    ID int64 ` + "`json:\"id\" db:\"id\"`" + `

    Name  string ` + "`json:\"name\" db:\"name\"`" + `
    Email string ` + "`json:\"email\" db:\"email\"`" + `

    // @gometa:api readonly=true
    CreatedAt string ` + "`json:\"created_at\" db:\"created_at\"`" + `

    // @gometa:api readonly=true
    UpdatedAt string ` + "`json:\"updated_at\" db:\"updated_at\"`" + `
}
` + "```" + `

---

### Step 4: Generate Complete CRUD API

` + "```bash" + `
gometa compile
` + "```" + `

**What gets generated:**
` + "```" + `
Successfully generated code: 8 files
- user_handler.go: 4160 bytes (Echo handlers)
- user_service.go: 1915 bytes
- user_repository.go: 2758 bytes
- user_validator.go: 337 bytes
- user_dto.go: 123 bytes
- user_model.go: 615 bytes
- user_test.go: 3938 bytes
- user_migration.sql: 364 bytes
Success rate: 100%%

✓ Build complete!
Executable: ./bin/api
` + "```" + `

For each model, you get:
- **Handler** - Echo HTTP endpoints (Create, Get, List, Update, Delete)
- **Service** - Business logic layer
- **Repository** - Database operations
- **Tests** - Complete test suite with mocks
- **Migration** - SQL schema
- **Routes** - Auto-registered in ` + "`cmd/api/provider/routes.go`" + `

---

### Step 5: Run Your API

` + "```bash" + `
# Apply database migrations
./bin/api migrate

# Start the server
./bin/api
` + "```" + `

**Output:**
` + "```" + `
[INFO] Initializing api application...
[INFO] Application initialized successfully
[INFO] Starting server on 0.0.0.0:8080
[INFO] Health check: http://localhost:8080/health
` + "```" + `

**Your API is now running!** 🎉

---

## 🧪 Test Your API

### Health Check
` + "```bash" + `
curl http://localhost:8080/health
` + "```" + `

**Response:**
` + "```json" + `
{
  "status": "ok",
  "app": "api"
}
` + "```" + `

### Create a User
` + "```bash" + `
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com"
  }'
` + "```" + `

**Response:**
` + "```json" + `
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "created_at": "2025-11-06T16:00:00Z",
  "updated_at": "2025-11-06T16:00:00Z"
}
` + "```" + `

### List All Users
` + "```bash" + `
curl http://localhost:8080/api/v1/users
` + "```" + `

### Get User by ID
` + "```bash" + `
curl http://localhost:8080/api/v1/users/1
` + "```" + `

### Update User
` + "```bash" + `
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Smith",
    "email": "john.smith@example.com"
  }'
` + "```" + `

### Delete User
` + "```bash" + `
curl -X DELETE http://localhost:8080/api/v1/users/1
` + "```" + `

---

## 📚 Generated API Endpoints

For each model, GoMeta generates these endpoints:

| Method | Endpoint | Description |
|--------|----------|-------------|
| ` + "`POST`" + ` | ` + "`/api/v1/{resource}`" + ` | Create new resource |
| ` + "`GET`" + ` | ` + "`/api/v1/{resource}`" + ` | List all resources |
| ` + "`GET`" + ` | ` + "`/api/v1/{resource}/:id`" + ` | Get resource by ID |
| ` + "`PUT`" + ` | ` + "`/api/v1/{resource}/:id`" + ` | Update resource |
| ` + "`DELETE`" + ` | ` + "`/api/v1/{resource}/:id`" + ` | Delete resource |

**Example for User model:**
- ` + "`POST /api/v1/users`" + ` - Create user
- ` + "`GET /api/v1/users`" + ` - List users
- ` + "`GET /api/v1/users/:id`" + ` - Get user
- ` + "`PUT /api/v1/users/:id`" + ` - Update user
- ` + "`DELETE /api/v1/users/:id`" + ` - Delete user

---

## 🧪 Run Tests

` + "```bash" + `
# Run all tests
go test ./app/domain/...

# Run tests for specific domain
go test ./app/domain/user -v

# Run with coverage
go test ./app/domain/... -cover
` + "```" + `

**Example output:**
` + "```" + `
=== RUN   TestCreateUser
--- PASS: TestCreateUser (0.00s)
=== RUN   TestGetUser
--- PASS: TestGetUser (0.00s)
=== RUN   TestListUser
--- PASS: TestListUser (0.00s)
=== RUN   TestUpdateUser
--- PASS: TestUpdateUser (0.00s)
=== RUN   TestDeleteUser
--- PASS: TestDeleteUser (0.00s)
PASS
ok      %s/app/domain/user    0.438s
` + "```" + `

---

## 🏗️ Project Structure

` + "```" + `
%s/
├── app/
│   ├── domain/              # Generated domain code
│   │   └── user/            # User domain (after gometa compile)
│   │       ├── user_handler.go      # HTTP handlers
│   │       ├── user_service.go      # Business logic
│   │       ├── user_repository.go   # Database access
│   │       ├── user_dto.go          # DTOs
│   │       ├── user_validator.go    # Validation
│   │       ├── user_model.go        # Domain model
│   │       └── user_test.go         # Tests
│   │
│   ├── lib/                 # Shared libraries
│   │   ├── database/        # Database connection
│   │   ├── logger/          # Logging
│   │   └── middleware/      # Middleware
│   │
│   └── pkg/                 # Shared packages
│       └── model/           # Your models (you edit these)
│           └── user.go
│
├── cmd/                     # Applications
│   └── api/                 # API application (after gometa create)
│       ├── main.go
│       └── provider/
│           ├── provider.go  # Echo server
│           └── routes.go    # Auto-generated routes
│
├── database/
│   └── migrations/          # SQL migrations
│       └── user_migration.sql
│
├── bin/                     # Compiled binaries
│   └── api
│
├── go.mod
├── gometa.yaml              # Configuration
├── README.md                # Project overview
└── QUICK_START.md           # This file
` + "```" + `

---

## ⚙️ Configuration (gometa.yaml)

Your ` + "`gometa.yaml`" + ` controls GoMeta's behavior:

` + "```yaml" + `
version: "1.0"

project:
  name: "%s"
  module: "%s"
  root: "."

# Applications (populated when you run 'gometa create')
apps: []

server:
  port: %d
  host: "%s"

paths:
  models: "./app/pkg/model"
  generated: "./app/domain"
  templates: "./templates"

database:
  dialect: "%s"
` + "```" + `

---

## 🎨 Next Steps

### 1. Add More Models

` + "```bash" + `
gometa make model Product
gometa make model Order
gometa compile
` + "```" + `

### 2. Add Relationships

` + "```go" + `
// app/pkg/model/order.go
type Order struct {
    ID     int64 ` + "`json:\"id\" db:\"id\"`" + `
    UserID int64 ` + "`json:\"user_id\" db:\"user_id\"`" + ` // Foreign key
    Total  float64 ` + "`json:\"total\" db:\"total\"`" + `
}
` + "```" + `

### 3. Customize Handlers

After generation, customize in ` + "`app/domain/{model}/{model}_handler.go`" + `:

` + "```go" + `
func (h *UserHandler) Create(c echo.Context) error {
    var req CreateUserRequest
    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{
            "error": "Invalid request body: " + err.Error(),
        })
    }

    // Add custom validation
    if len(req.Name) < 3 {
        return c.JSON(http.StatusBadRequest, map[string]string{
            "error": "Name must be at least 3 characters",
        })
    }

    user, err := h.service.Create(c, &req)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{
            "error": err.Error(),
        })
    }

    return c.JSON(http.StatusCreated, user)
}
` + "```" + `

### 4. Add Authentication Middleware

` + "```go" + `
// app/lib/middleware/auth.go
package middleware

import "github.com/labstack/echo/v4"

func Auth() echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            token := c.Request().Header.Get("Authorization")
            if token == "" {
                return echo.ErrUnauthorized
            }
            // Validate token...
            return next(c)
        }
    }
}
` + "```" + `

Then use in ` + "`cmd/api/provider/provider.go`" + `:

` + "```go" + `
import "%s/app/lib/middleware"

func Initialize(l *logger.Logger) (func(), error) {
    // ...
    e.Use(middleware.Auth())
    // ...
}
` + "```" + `

### 5. Create Multiple Apps

` + "```bash" + `
# API for external clients
gometa create api --description "Public REST API"

# Admin panel
gometa create admin --description "Admin panel"

# Background worker
gometa create worker --description "Background jobs"
` + "```" + `

---

## 🔧 Common Commands

| Command | Description |
|---------|-------------|
| ` + "`gometa create <app>`" + ` | Create new application |
| ` + "`gometa make model <Name>`" + ` | Create new model |
| ` + "`gometa compile`" + ` | Generate code & build |
| ` + "`gometa compile --no-build`" + ` | Generate code only |
| ` + "`./bin/api`" + ` | Run application |
| ` + "`./bin/api migrate`" + ` | Run migrations |
| ` + "`go test ./...`" + ` | Run all tests |

---

## 🐛 Troubleshooting

### Port already in use
` + "```bash" + `
# Use different port
PORT=3000 ./bin/api
` + "```" + `

### Database issues
` + "```bash" + `
# Rerun migrations
./bin/api migrate
` + "```" + `

### Build errors
` + "```bash" + `
# Clean and rebuild
go clean
go mod tidy
gometa compile
` + "```" + `

---

## 📖 Documentation

- **README.md** - Project overview
- **gometa.yaml** - Configuration reference
- Full GoMeta docs: https://github.com/kousha/gometa

---

## 🎉 You're Ready!

You now have everything you need to build a production-ready RESTful API:

- ✅ Echo Framework with middleware
- ✅ Automatic code generation
- ✅ Complete test coverage
- ✅ Database migrations
- ✅ Clean architecture

**Build something awesome! 🚀**

---

**Need Help?**
- Issues: https://github.com/kousha/gometa/issues
- Docs: Full documentation in README.md
`, s.config.ProjectName, s.config.DBDialect, s.config.ModuleName, s.config.ModuleName, s.config.ProjectName, s.config.ProjectName, s.config.ModuleName, s.config.ServerPort, s.config.ServerHost, s.config.DBDialect, s.config.ModuleName)

	path := filepath.Join(s.config.OutputDir, "QUICK_START.md")
	return os.WriteFile(path, []byte(content), 0644)
}
