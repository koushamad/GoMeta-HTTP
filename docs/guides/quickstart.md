# Quickstart Guide

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Get Started in 5 Minutes

This guide will help you generate your first web application with GoMeta-HTTP.

## Prerequisites

- Go 1.21 or later
- SQLite (for database)

## Installation

### Download Binary

```bash
# macOS/Linux
curl -L https://github.com/iRavenIO/GoMeta-HTTP/releases/latest/download/gometa-$(uname -s)-$(uname -m) -o gometa
chmod +x gometa
sudo mv gometa /usr/local/bin/

# Windows (PowerShell)
# Download from https://github.com/iRavenIO/GoMeta-HTTP/releases
```

### Build from Source

```bash
git clone https://github.com/iRavenIO/GoMeta-HTTP.git
cd GoMeta-HTTP
go build -o bin/gometa ./cmd/gometa
export PATH=$PATH:$(pwd)/bin
```

## Create Your First Project

### 1. Initialize Project

```bash
gometa init blog-api
cd blog-api
```

This creates:
```
blog-api/
├── gometa.yaml       # Project configuration
├── go.mod
└── README.md
```

### 2. Define Your Data Model

Edit `gometa.yaml`:

```yaml
name: blog-api
version: 1.0.0

database:
  dialect: sqlite
  connection: blog.db

models:
  - name: Post
    fields:
      - name: id
        type: int
        primary: true
        auto_increment: true

      - name: title
        type: string
        required: true
        max_length: 200

      - name: content
        type: text
        required: true

      - name: author_id
        type: int
        required: true

      - name: published_at
        type: timestamp
        nullable: true

      - name: created_at
        type: timestamp
        auto_now_add: true

      - name: updated_at
        type: timestamp
        auto_now: true

  - name: Author
    fields:
      - name: id
        type: int
        primary: true
        auto_increment: true

      - name: name
        type: string
        required: true

      - name: email
        type: string
        required: true
        unique: true

      - name: created_at
        type: timestamp
        auto_now_add: true

rest:
  enabled: true
  prefix: /api/v1

  endpoints:
    - model: Post
      methods: [GET, POST, PUT, DELETE]

    - model: Author
      methods: [GET, POST, PUT, DELETE]
```

### 3. Generate Code

```bash
gometa compile
```

This generates:
```
blog-api/
├── models/
│   ├── post.go
│   └── author.go
├── repositories/
│   ├── post_repository.go
│   └── author_repository.go
├── handlers/
│   ├── post_handler.go
│   └── author_handler.go
├── migrations/
│   └── 001_initial_schema.sql
├── routes/
│   └── routes.go
├── main.go
└── server.go
```

### 4. Run Migrations

```bash
go run main.go migrate up
```

### 5. Start Server

```bash
go run main.go serve
```

Server starts at `http://localhost:8080`

## Test Your API

### Create an Author

```bash
curl -X POST http://localhost:8080/api/v1/authors \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com"
  }'
```

Response:
```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "created_at": "2025-11-07T10:00:00Z"
}
```

### Create a Post

```bash
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My First Post",
    "content": "This is my first blog post!",
    "author_id": 1
  }'
```

### List Posts

```bash
curl http://localhost:8080/api/v1/posts
```

### Get Single Post

```bash
curl http://localhost:8080/api/v1/posts/1
```

### Update Post

```bash
curl -X PUT http://localhost:8080/api/v1/posts/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Title",
    "content": "Updated content",
    "author_id": 1,
    "published_at": "2025-11-07T10:00:00Z"
  }'
```

### Delete Post

```bash
curl -X DELETE http://localhost:8080/api/v1/posts/1
```

## Next Steps

### Add Authentication

Add policy configuration to `gometa.yaml`:

```yaml
policies:
  - name: AuthRequired
    type: jwt
    config:
      secret: your-secret-key
      header: Authorization
```

Apply to endpoints:

```yaml
rest:
  endpoints:
    - model: Post
      methods: [POST, PUT, DELETE]
      policies: [AuthRequired]
```

### Add Validation

Add validation rules:

```yaml
models:
  - name: Post
    fields:
      - name: title
        type: string
        required: true
        min_length: 5
        max_length: 200

      - name: content
        type: text
        required: true
        min_length: 10
```

### Add Relationships

Define relationships:

```yaml
models:
  - name: Post
    relationships:
      - type: belongs_to
        model: Author
        foreign_key: author_id
```

### Customize Generated Code

Edit generated files directly. GoMeta won't overwrite your changes unless you use the `--force` flag.

## Common Commands

```bash
# Initialize project
gometa init <project-name>

# Generate code
gometa compile

# Run migrations
go run main.go migrate up
go run main.go migrate down

# Start server
go run main.go serve

# Get help
gometa --help
```

## Project Structure

```
your-project/
├── gometa.yaml          # Configuration
├── main.go              # Entry point
├── server.go            # HTTP server
├── models/              # Data models
├── repositories/        # Database layer
├── handlers/            # HTTP handlers
├── routes/              # Route definitions
├── middleware/          # Custom middleware
├── migrations/          # Database migrations
└── config/              # App configuration
```

## Learn More

- [YAML Configuration Guide](./yaml-configuration.md)
- [REST API Generation](./rest-api-generation.md)
- [Database Migrations](./database-migrations.md)
- [Authentication & Authorization](./authentication.md)

---

*Need help? Check [Troubleshooting](./troubleshooting.md) or [FAQ](./faq.md).*
