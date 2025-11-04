---
title: "GoMeta Admin Module"
type: "module-readme"
description: "Admin panel metadata generator for GoMeta that transforms Go structs into structured JSON/YAML metadata for automatic CRUD interface creation with field configurations, validation rules, and relationship detection"
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "admin"
  - "crud"
  - "metadata"
  - "ui-generation"
  - "module"
  - "gometa"
audience:
  - "developers"
  - "module-authors"
structure:
  has_toc: true
  has_code_examples: true
  has_tables: true
  sections:
    - "Overview"
    - "Features"
    - "Usage"
    - "Configuration"
    - "Field Widget Mapping"
    - "Validation Rules"
    - "Relationships"
    - "Output Structure"
    - "Context Data"
    - "Events"
    - "Dependencies"
coverage: "Complete admin metadata generation with widget inference, validation extraction, and relationship detection"
language: "go"
complexity: "intermediate"
dependencies:
  - "parser"
related_documents:
  - "ARCHITECTURE_DESIGN_PO-056.md"
module_info:
  name: "admin"
  priority: "P2"
  depends_on:
    - "parser"
  test_coverage: "71.2%"
version: "1.0"
last_updated: "2025-11-04"
---

# Admin Module

The Admin Module generates comprehensive admin panel metadata from parsed Go structs, enabling automatic creation of CRUD interfaces, field configurations, validation rules, and action definitions.

## Overview

The Admin Module transforms struct definitions into structured JSON metadata that describes how each entity should be displayed and edited in an admin interface (like React Admin, Django Admin, etc.).

## Features

- **Automatic UI Widget Inference**: Maps Go types to appropriate UI widgets (text, number, email, date, etc.)
- **Validation Rule Extraction**: Extracts validation rules from struct tags
- **Relationship Detection**: Identifies foreign keys and relationships between entities
- **Standard CRUD Actions**: Generates Create, Read, Update, Delete, List, and Bulk actions
- **Field Configuration**: Configures sortable, searchable, filterable fields
- **JSON Schema Generation**: Produces JSON Schema compatible metadata

## Usage

### Basic Usage

```go
import (
	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/modules/admin"
	"github.com/kousha/gometa/modules/parser"
)

// Create runtime and register modules
runtime := core.NewRuntime(config, logger)
runtime.Register(parser.NewParser())
runtime.Register(admin.New())

// Execute pipeline
if err := runtime.Execute(); err != nil {
	log.Fatal(err)
}

// Retrieve admin metadata
ctx := runtime.GetContext()
metadataRaw, _ := ctx.Get("admin.metadata")
metadata := metadataRaw.(map[string]*admin.AdminMetadata)

// Access metadata for specific entity
userMetadata := metadata["User"]
fmt.Printf("Entity: %s\\n", userMetadata.EntityName)
fmt.Printf("Fields: %d\\n", len(userMetadata.Fields))
fmt.Printf("Actions: %d\\n", len(userMetadata.Actions))
```

### Custom Configuration

```go
config := &admin.AdminConfig{
	OutputFormat:         admin.OutputJSON,
	GenerateJSONSchema:   true,
	IncludeRelationships: true,
	IncludeActions:       true,
	IncludeValidation:    true,
}

module := admin.NewWithConfig(config)
runtime.Register(module)
```

## Field Widget Mapping

The module automatically infers appropriate UI widgets based on field types and tags:

| Go Type | Struct Tags | Widget |
|---------|-------------|--------|
| `string` | - | `text` |
| `string` | `validate:"email"` | `email` |
| `string` | `validate:"url"` | `url` |
| `string` | Field name contains "password" | `password` |
| `string` | Field name contains "bio"/"description" | `textarea` |
| `int`, `int64`, `float64` | - | `number` |
| `bool` | - | `checkbox` |
| `time.Time` | - | `datetime` |
| `[]byte` | - | `file` |
| `*User`, `[]Post` | Relationship fields | `reference` / `multiselect` |
| `map[string]interface{}` | - | `json` |

### Explicit Widget Assignment

```go
type User struct {
	Bio string `json:"bio" admin:widget:"richtext"`
}
```

## Validation Rules

The module extracts validation rules from `validate` struct tags:

```go
type User struct {
	Email string `json:"email" validate:"required,email"`           // Required email field
	Name  string `json:"name" validate:"required,min=2,max=100"`  // Min/max length
	Age   int    `json:"age" validate:"min=18,max=120"`           // Numeric range
}
```

Generated metadata includes:
- Required fields
- Min/max length constraints
- Min/max value constraints
- Pattern/regex validation
- Custom validators

## Field Options

For select/radio fields, use `oneof` validator:

```go
type User struct {
	Role string `json:"role" validate:"oneof=admin user guest"`
}
```

Or use explicit enum annotation:

```go
type Post struct {
	Status string `json:"status" admin:enum:"draft:Draft,published:Published,archived:Archived"`
}
```

## Field Display Configuration

Control where fields appear:

```go
type User struct {
	ID        uint   `json:"id" admin:"read_only"`                    // Read-only field
	Password  string `json:"-" admin:widget:"password"`                // Hidden in JSON, password widget
	CreatedAt time.Time `json:"created_at" admin:show:"list,detail"`  // Show in list and detail only
}
```

## Relationships

The module automatically detects relationships:

```go
type Post struct {
	AuthorID uint  `json:"author_id"` // Foreign key
	Author   *User `json:"author"`    // Belongs-to relationship
	Tags     []Tag `json:"tags"`       // Has-many relationship
}
```

Generated relationship metadata includes:
- Relationship type (belongs_to, has_one, has_many)
- Target entity
- Foreign key field
- Display field for UI
- Search fields

## Generated Actions

Standard actions generated for each entity:

- **list**: List all entities (`GET /api/users`)
- **create**: Create new entity (`POST /api/users`)
- **read**: View entity details (`GET /api/users/:id`)
- **update**: Update entity (`PUT /api/users/:id`)
- **delete**: Delete entity (`DELETE /api/users/:id`)
- **bulk_delete**: Delete multiple entities (`POST /api/users/bulk-delete`)

## Output Structure

Example generated metadata:

```json
{
  "entity_name": "User",
  "table_name": "users",
  "plural_name": "Users",
  "description": "User account information",
  "fields": [
    {
      "name": "Email",
      "type": "string",
      "json_name": "email",
      "label": "Email",
      "widget": "email",
      "required": true,
      "sortable": true,
      "searchable": true,
      "show_in_list": true,
      "show_in_create": true,
      "validators": ["required", "email"]
    }
  ],
  "actions": [
    {
      "name": "create",
      "type": "create",
      "label": "Create User",
      "scope": "global",
      "endpoint": "/api/users",
      "method": "POST"
    }
  ],
  "validation_rules": [
    {
      "field": "email",
      "rules": ["required", "email"]
    }
  ]
}
```

## Context Data

The module stores the following in context:

- `admin.metadata`: Map of entity name → AdminMetadata
- `admin.summary`: Summary statistics (entity/field/action counts)
- `admin.entity_count`: Total number of entities
- `admin.field_count`: Total number of fields
- `admin.action_count`: Total number of actions

## Events

The module publishes these events:

- `admin.init`: Module initialized
- `admin.entity_processed`: Entity metadata generated (per entity)
- `admin.complete`: All metadata generation complete

## Dependencies

- **parser**: Must run before admin module (provides enriched structs)

## Module Priority

Priority: **P2 (Normal)** - Runs after core modules (parser) but before low-priority modules.

## Test Coverage

**71.2%** statement coverage with comprehensive tests for:
- Widget inference
- Field detection (read-only, required, sortable)
- Metadata generation
- Action generation
- Validation extraction

## Example Struct

```go
// User represents a user account
type User struct {
	ID        uint      `json:"id"`
	Email     string    `json:"email" validate:"required,email"`
	Name      string    `json:"name" validate:"required,min=2,max=100"`
	Bio       string    `json:"bio" validate:"max=500"`
	Active    bool      `json:"active"`
	Role      string    `json:"role" validate:"oneof=admin user guest"`
	Avatar    string    `json:"avatar" admin:widget:"image"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	ProfileID uint     `json:"profile_id"`
	Profile   *Profile `json:"profile"`
	Posts     []Post   `json:"posts"`
}
```

This generates complete admin metadata with:
- 9 fields with appropriate widgets
- Email, name, bio validation
- Role field with select widget (3 options)
- Avatar as image upload
- Timestamps as read-only
- Relationships to Profile and Post

## Architecture

See [ARCHITECTURE_DESIGN_PO-056.md](../../ARCHITECTURE_DESIGN_PO-056.md) for detailed architecture documentation.

## License

Part of the GoMeta project.
