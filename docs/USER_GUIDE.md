# GoMeta User Guide

**Version:** 1.0.0
**Last Updated:** November 7, 2025

Welcome to the GoMeta User Guide! This comprehensive guide will help you get started with GoMeta, a powerful code generation framework for building RESTful APIs in Go.

## Table of Contents

1. [Introduction](#introduction)
2. [Installation](#installation)
3. [Quick Start](#quick-start)
4. [Core Concepts](#core-concepts)
5. [Configuration](#configuration)
6. [Creating Models](#creating-models)
7. [Generating Code](#generating-code)
8. [Running Your Application](#running-your-application)
9. [Advanced Features](#advanced-features)
10. [Troubleshooting](#troubleshooting)
11. [Best Practices](#best-practices)

---

## Introduction

GoMeta is a code generation framework that automates the creation of RESTful API boilerplate code. It uses a modular architecture with:

- **DAG-based dependency resolution** for module execution order
- **Template-driven code generation** for flexibility
- **Comprehensive error handling** with recovery strategies
- **Plugin system** for extensibility
- **91.4% test coverage** for reliability

### What GoMeta Generates

- HTTP handlers with proper status codes
- Service layer with business logic
- Repository layer for data persistence
- Input validation
- DTOs (Data Transfer Objects)
- Database migrations
- RBAC policy middleware
- Admin UI components
- CLI commands

---

## Installation

### Prerequisites

- **Go 1.21 or higher**
- **Git** for version control
- Basic knowledge of Go and REST APIs

### Install GoMeta

```bash
# Clone the repository
git clone https://github.com/iRavenIO/GoMeta-HTTP.git
cd GoMeta-HTTP

# Build GoMeta
go build -o bin/gometa .

# Add to PATH (optional)
export PATH=$PATH:$(pwd)/bin

# Verify installation
gometa version
```

---

## Quick Start

### Step 1: Create a New Project

```bash
# Create project directory
mkdir my-api && cd my-api

# Initialize GoMeta project
gometa init

# This creates:
# - gometa.yaml (configuration)
# - app/models/ (for your models)
# - generated/ (for generated code)
# - templates/ (custom templates)
```

### Step 2: Define Your First Model

Create `app/models/user.go`:

```go
package models

// User represents a user in the system
// @gometa:api endpoints=crud
// @gometa:api base_path=/api/v1/users
type User struct {
    // @gometa:field readonly
    ID string `json:"id" gometa:"primary_key"`

    // @gometa:field required
    Username string `json:"username" gometa:"unique"`

    // @gometa:field required
    Email string `json:"email" gometa:"unique"`

    // @gometa:field writeonly
    Password string `json:"password,omitempty"`

    // @gometa:field readonly
    CreatedAt string `json:"created_at"`

    // @gometa:field readonly
    UpdatedAt string `json:"updated_at"`
}
```

### Step 3: Generate Code

```bash
# Generate all code
gometa generate

# This creates:
# - generated/handler/user_handler.go
# - generated/service/user_service.go
# - generated/repository/user_repository.go
# - generated/validator/user_validator.go
# - generated/dto/user_dto.go
```

### Step 4: Run Your Application

```bash
# Build the application
go build -o bin/myapi .

# Run the server
./bin/myapi serve --port 8080

# Your API is now running at http://localhost:8080
```

### Step 5: Test Your API

```bash
# Create a user
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"username":"john","email":"john@example.com","password":"secret123"}'

# Get all users
curl http://localhost:8080/api/v1/users

# Get specific user
curl http://localhost:8080/api/v1/users/{id}

# Update user
curl -X PUT http://localhost:8080/api/v1/users/{id} \
  -H "Content-Type: application/json" \
  -d '{"username":"john_updated"}'

# Delete user
curl -X DELETE http://localhost:8080/api/v1/users/{id}
```

---

## Core Concepts

### 1. Modules

GoMeta uses a modular architecture where each module handles a specific task:

- **Parser Module**: Parses Go source files and extracts model definitions
- **Generator Module**: Generates code from templates
- **Migration Module**: Creates and manages database migrations
- **Policy Module**: Generates RBAC middleware
- **Admin Module**: Creates admin UI components
- **CLI Module**: Generates command-line interfaces

### 2. Dependency Resolution

Modules can depend on other modules. GoMeta uses a DAG (Directed Acyclic Graph) to:

- Automatically determine execution order
- Detect circular dependencies
- Support parallel execution where possible
- Priority-based ordering for independent modules

### 3. Context

The Context object is passed to all modules and provides:

- Configuration access
- Shared state between modules
- Logger instance
- Event bus for inter-module communication
- Transaction support

### 4. Event Bus

Modules can publish and subscribe to events:

```go
// Subscribe to events
ctx.EventBus.Subscribe("after.parse", func(event core.Event) {
    // Handle the event
    fmt.Printf("Models parsed: %v\n", event.Data)
})

// Publish events
ctx.EventBus.Publish("after.generate", "generator", generatedFiles)
```

---

## Configuration

### gometa.yaml

The main configuration file controls all aspects of GoMeta:

```yaml
version: "1.0"

project:
  name: "my-api"
  module: "github.com/user/my-api"
  root: "."

server:
  port: 8080
  host: "0.0.0.0"

paths:
  models: "./app/models"
  generated: "./generated"
  templates: "./templates"
  plugins: "./plugins"

database:
  driver: "sqlite"      # sqlite, postgres, mysql
  connection: "app.db"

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
      format: true       # Run gofmt on generated files
      overwrite: true    # Overwrite existing files

  migration:
    enabled: true
    config:
      directory: "./migrations"
      table: "schema_migrations"

  policy:
    enabled: false
    config:
      output: "./generated/policy"

  admin:
    enabled: false
    config:
      output: "./generated/admin"

logging:
  level: "info"    # debug, info, warn, error
  format: "text"   # text, json
  output: "stdout" # stdout, stderr, file

plugins:
  enabled: false
  autoload: false
  directory: "./plugins"
```

### Environment Variables

Override configuration with environment variables:

```bash
export GOMETA_LOG_LEVEL=debug
export GOMETA_SERVER_PORT=3000
export GOMETA_DATABASE_CONNECTION=postgres://localhost/mydb

gometa serve
```

---

## Creating Models

### Basic Model

```go
package models

type Product struct {
    ID    string  `json:"id"`
    Name  string  `json:"name"`
    Price float64 `json:"price"`
}
```

### GoMeta Annotations

Control code generation with annotations:

```go
// @gometa:api endpoints=crud
// @gometa:api base_path=/api/v1/products
// @gometa:api auth=required
type Product struct {
    // Primary key - readonly
    // @gometa:field readonly
    ID string `json:"id" gometa:"primary_key"`

    // Required field with validation
    // @gometa:field required min=3 max=100
    Name string `json:"name"`

    // Optional field with default
    // @gometa:field default=0.0
    Price float64 `json:"price"`

    // Writeonly field (passwords, etc)
    // @gometa:field writeonly
    SecretKey string `json:"-"`

    // Computed field
    // @gometa:field computed
    FullName string `json:"full_name"`

    // Relationships
    // @gometa:relation belongsTo=Category
    CategoryID string `json:"category_id"`
    Category   *Category `json:"category,omitempty"`

    // Timestamps
    // @gometa:field readonly
    CreatedAt string `json:"created_at"`

    // @gometa:field readonly
    UpdatedAt string `json:"updated_at"`
}
```

### Struct Tags

GoMeta recognizes standard Go struct tags:

- `json` - JSON serialization
- `gometa` - GoMeta-specific directives
- `validate` - Validation rules

```go
type User struct {
    Email string `json:"email" gometa:"unique" validate:"required,email"`
}
```

---

## Generating Code

### Generate All

```bash
# Generate everything
gometa generate

# With verbose output
gometa generate --verbose

# Dry run (show what would be generated)
gometa generate --dry-run
```

### Generate Specific Modules

```bash
# Only parse models
gometa generate --module=parser

# Only generate code
gometa generate --module=generator

# Multiple modules
gometa generate --module=parser,generator
```

### Watch Mode

Automatically regenerate on file changes:

```bash
gometa watch
```

### Clean Generated Code

```bash
# Remove all generated files
gometa clean

# Remove specific module output
gometa clean --module=generator
```

---

## Running Your Application

### Development Mode

```bash
# Run with default settings
gometa serve

# Custom port and host
gometa serve --port 3000 --host 0.0.0.0

# With auto-reload
gometa serve --reload
```

### Production Mode

```bash
# Build optimized binary
go build -ldflags="-s -w" -o bin/myapi .

# Run in production
./bin/myapi serve --env production
```

### Using Docker

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o bin/myapi .

FROM alpine:latest
COPY --from=builder /app/bin/myapi /usr/local/bin/
EXPOSE 8080
CMD ["myapi", "serve"]
```

---

## Advanced Features

### Custom Templates

Override default templates:

1. Create `templates/handler.go.tmpl`:

```go
package handler

import (
    "net/http"
    "github.com/gorilla/mux"
)

type {{.Name}}Handler struct {
    service *service.{{.Name}}Service
}

func New{{.Name}}Handler() *{{.Name}}Handler {
    return &{{.Name}}Handler{
        service: service.New{{.Name}}Service(),
    }
}

// Custom implementation
func (h *{{.Name}}Handler) List(w http.ResponseWriter, r *http.Request) {
    // Your custom code
}
```

2. Regenerate:

```bash
gometa generate
```

### Plugins

Extend GoMeta with plugins:

```go
// plugins/myvalidator/main.go
package main

import "github.com/kousha/gometa/sdk/plugin"

type MyValidatorPlugin struct{}

func (p *MyValidatorPlugin) Name() string {
    return "myvalidator"
}

func (p *MyValidatorPlugin) Execute(ctx plugin.Context) error {
    // Your plugin logic
    return nil
}

func main() {
    plugin.Serve(&MyValidatorPlugin{})
}
```

Build and use:

```bash
go build -o plugins/myvalidator.so ./plugins/myvalidator
```

### Middleware

Add custom middleware:

```go
// middleware/auth.go
package middleware

func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Check authentication
        token := r.Header.Get("Authorization")
        if token == "" {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }

        next.ServeHTTP(w, r)
    })
}
```

### Database Migrations

```bash
# Create migration
gometa migrate create add_users_table

# Run migrations
gometa migrate up

# Rollback
gometa migrate down

# Status
gometa migrate status
```

### RBAC Policies

Define policies in `policies/rbac.yaml`:

```yaml
roles:
  admin:
    permissions:
      - users:*
      - products:*

  user:
    permissions:
      - products:read
      - profile:*

policies:
  - resource: users
    action: create
    roles: [admin]

  - resource: products
    action: read
    roles: [admin, user]
```

Generate middleware:

```bash
gometa generate --module=policy
```

---

## Troubleshooting

### Common Issues

#### 1. Generation Fails

```
Error: failed to parse models
```

**Solution:**
- Check model syntax
- Ensure annotations are correct
- Run `gometa generate --verbose` for details

#### 2. Circular Dependencies

```
Error: Circular dependency detected: parser → generator → parser
```

**Solution:**
- Review module dependencies in `gometa.yaml`
- Remove circular references

#### 3. Build Errors

```
Error: undefined: generatedModule
```

**Solution:**
```bash
go mod tidy
gometa generate
go build
```

#### 4. Port Already in Use

```
Error: listen tcp :8080: bind: address already in use
```

**Solution:**
```bash
# Use different port
gometa serve --port 8081

# Or kill existing process
lsof -ti:8080 | xargs kill
```

### Enable Debug Logging

```bash
export GOMETA_LOG_LEVEL=debug
gometa generate
```

### Get Help

```bash
# General help
gometa --help

# Command-specific help
gometa generate --help
gometa serve --help
```

---

## Best Practices

### 1. Model Organization

```
app/
├── models/
│   ├── user.go
│   ├── product.go
│   └── category.go
└── types/
    └── enums.go
```

### 2. Keep Models Simple

- One model per file
- Clear, descriptive names
- Minimal logic in models
- Use annotations sparingly

### 3. Version Control

Add to `.gitignore`:

```
generated/
bin/
*.db
.env
```

Commit:
- `app/models/`
- `gometa.yaml`
- `templates/` (if customized)
- Documentation

### 4. Testing

```go
// Test generated handlers
func TestUserHandler_Create(t *testing.T) {
    handler := handler.NewUserHandler()
    req := httptest.NewRequest("POST", "/users", body)
    w := httptest.NewRecorder()

    handler.Create(w, req)

    assert.Equal(t, http.StatusCreated, w.Code)
}
```

### 5. Security

- Never commit secrets to `gometa.yaml`
- Use environment variables for sensitive data
- Enable authentication on all endpoints
- Validate all user input
- Use HTTPS in production

### 6. Performance

- Use caching where appropriate
- Add database indexes
- Enable compression
- Use connection pooling
- Monitor with metrics

### 7. Documentation

- Document all models with comments
- Keep README up-to-date
- Document custom templates
- Maintain API documentation

---

## Next Steps

- Read the [Architecture Guide](./ARCHITECTURE.md)
- Check out [Example Projects](../examples/)
- Learn about [Plugin Development](./PLUGIN_DEVELOPMENT.md)
- Join our [Community](https://github.com/iRavenIO/GoMeta-HTTP/discussions)

---

## Support

- **Issues**: https://github.com/iRavenIO/GoMeta-HTTP/issues
- **Discussions**: https://github.com/iRavenIO/GoMeta-HTTP/discussions
- **Documentation**: https://gometa.dev/docs

---

**Happy Coding with GoMeta! 🚀**
