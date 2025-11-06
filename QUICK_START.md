# GoMeta Quick Start Guide

Complete step-by-step guide to building RESTful APIs with GoMeta and Echo Framework v4.

---

## 🚀 What You'll Build

By following this guide, you'll create a complete RESTful API with:
- ✅ Full CRUD operations
- ✅ Echo Framework v4 integration
- ✅ Automatic route registration
- ✅ Database operations (SQLite/PostgreSQL/MySQL)
- ✅ Complete test suite
- ✅ Swagger documentation

**Time to complete:** ~10 minutes

---

## 📋 Prerequisites

- Go 1.21 or higher
- Basic understanding of REST APIs
- Terminal/command line access

---

## Step 1: Install GoMeta

### Option A: Build from Source (Recommended)

```bash
# Clone the repository
git clone https://github.com/kousha/gometa.git
cd GoMeta-HTTP

# Build the binary
go build -o bin/gometa

# Verify installation
./bin/gometa version
```

### Option B: Install via Go

```bash
go install github.com/kousha/gometa@latest
```

---

## Step 2: Create Your First Project

Create a new directory and initialize a GoMeta project:

```bash
# Create and enter project directory
mkdir blog-api
cd blog-api

# Initialize project with SQLite
/path/to/gometa init blog-api \
  --module github.com/yourusername/blog-api \
  --dialect sqlite
```

**What just happened?**
- Created project structure with folders for models, domains, and applications
- Generated `gometa.yaml` configuration file
- Created `go.mod` with Echo Framework dependency
- Set up database, logger, and middleware libraries

**Output:**
```
✓ Project 'blog-api' created successfully!

Next steps:
  1. cd blog-api
  2. Run 'go mod tidy' to install dependencies
  3. Run 'gometa create <app-name>' to create your first application
```

---

## Step 3: Install Dependencies

```bash
go mod tidy
```

This downloads:
- `github.com/labstack/echo/v4` - Web framework
- `github.com/mattn/go-sqlite3` - SQLite driver
- Other necessary dependencies

---

## Step 4: Create an Application

GoMeta supports multiple applications in one project. Let's create an API app:

```bash
/path/to/gometa create api --description "Blog REST API"
```

**Output:**
```
✓ Application 'api' created successfully!

Application structure:
  cmd/api/main.go
  cmd/api/provider/provider.go

Next steps:
  1. Run 'gometa make model <ModelName>' to create models
  2. Run 'gometa compile' to generate RESTful API code
  3. Run './bin/api' to start the application
```

**What was created:**

```
cmd/api/
├── main.go              # Application entry point
└── provider/
    └── provider.go      # Echo server with middleware (CORS, Logger, Recover)
```

The provider includes:
- Echo server initialization
- Built-in middleware (Logger, Recover, CORS)
- Health check endpoint (`/health`)
- Graceful shutdown (10-second timeout)
- Route registration system

---

## Step 5: Create Your First Model

Let's create a `Post` model for our blog:

```bash
/path/to/gometa make model Post
```

**Interactive prompts:**
```
✓ Using application: api

📋 Let's add fields to your model
(Default fields ID, CreatedAt, UpdatedAt are automatically included)

Enter field name (or press Enter to finish): title
Enter field name (or press Enter to finish): content
Enter field name (or press Enter to finish): author
Enter field name (or press Enter to finish): [press Enter to finish]

✓ Created model: app/pkg/model/post.go
```

**Generated model** (`app/pkg/model/post.go`):
```go
package model

// Post represents a post entity in the system.
// @gometa:model table=posts app=api
type Post struct {
    // @gometa:api readonly=true
    ID int64 `json:"id" db:"id"`

    Title   string `json:"title" db:"title"`
    Content string `json:"content" db:"content"`
    Author  string `json:"author" db:"author"`

    // @gometa:api readonly=true
    CreatedAt string `json:"created_at" db:"created_at"`

    // @gometa:api readonly=true
    UpdatedAt string `json:"updated_at" db:"updated_at"`
}
```

**Understanding annotations:**
- `@gometa:model` - Marks this struct for code generation
- `@gometa:api readonly=true` - Field excluded from Create/Update requests
- `table=posts` - Database table name
- `app=api` - Associates model with the API application

---

## Step 6: Generate Complete CRUD API

This is where the magic happens! One command generates everything:

```bash
/path/to/gometa compile
```

**Generation progress:**
```
time=2025-11-06 level=INFO msg="Starting code generation pipeline"
time=2025-11-06 level=INFO msg="Parsing models" count=1
time=2025-11-06 level=INFO msg="Generating code for struct" struct=Post
time=2025-11-06 level=INFO msg="Successfully generated code"

Successfully generated code: 8 files
- post_model.go: 615 bytes
- post_handler.go: 4160 bytes (Echo handlers)
- post_service.go: 1915 bytes
- post_repository.go: 2758 bytes
- post_validator.go: 337 bytes
- post_dto.go: 123 bytes
- post_test.go: 3938 bytes
- post_migration.sql: 364 bytes
Total: 14,210 bytes
Success rate: 100%

✓ Build complete!
Executable: ./bin/api
```

**What was generated:**

### 1. Handler (`app/domain/post/post_handler.go`)
Echo HTTP handlers with 5 endpoints:
```go
func (h *PostHandler) Create(c echo.Context) error {
    var req CreatePostRequest
    if err := c.Bind(&req); err != nil { // Automatic JSON binding
        return c.JSON(http.StatusBadRequest, map[string]string{
            "error": "Invalid request body: " + err.Error(),
        })
    }

    post, err := h.service.Create(c, &req)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{
            "error": err.Error(),
        })
    }

    return c.JSON(http.StatusCreated, post) // Clean response
}

// Also generated: Get, List, Update, Delete
```

### 2. Service (`app/domain/post/post_service.go`)
Business logic layer:
```go
func (s *postServiceImpl) Create(c echo.Context, req *CreatePostRequest) (*PostResponse, error) {
    id, err := s.repo.Create(c, req)
    if err != nil {
        return nil, fmt.Errorf("failed to create Post: %w", err)
    }
    return s.repo.GetByID(c, id)
}
```

### 3. Repository (`app/domain/post/post_repository.go`)
Database operations with prepared statements:
```go
func (r *postRepositoryImpl) Create(c echo.Context, req *CreatePostRequest) (int64, error) {
    now := time.Now()
    query := `
        INSERT INTO posts (created_at, updated_at, title, content, author)
        VALUES (?, ?, ?, ?, ?)`

    result, err := r.db.ExecContext(c.Request().Context(), query,
        now.Format(time.RFC3339), now.Format(time.RFC3339),
        req.Title, req.Content, req.Author)

    if err != nil {
        return 0, fmt.Errorf("failed to create Post: %w", err)
    }

    return result.LastInsertId()
}
```

### 4. Tests (`app/domain/post/post_test.go`)
Complete test suite with mocks:
```go
func TestCreatePost(t *testing.T) {
    // Setup
    e := echo.New()
    mockService := &MockPostService{}
    handler := NewPostHandler(mockService)

    reqBody := `{"title":"Test","content":"Content","author":"John"}`
    req := httptest.NewRequest(http.MethodPost, "/posts", strings.NewReader(reqBody))
    req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
    rec := httptest.NewRecorder()
    c := e.NewContext(req, rec)

    // Execute
    err := handler.Create(c)

    // Assert
    assert.NoError(t, err)
    assert.Equal(t, http.StatusCreated, rec.Code)
}

// Also generated: TestGet, TestList, TestUpdate, TestDelete
```

### 5. Migration (`database/migrations/post_migration.sql`)
Database schema:
```sql
CREATE TABLE IF NOT EXISTS posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    author TEXT NOT NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_posts_created_at ON posts (created_at);
CREATE INDEX IF NOT EXISTS idx_posts_updated_at ON posts (updated_at);
```

### 6. Routes (`cmd/api/provider/routes.go`)
Automatic route registration:
```go
// Code generated by GoMeta. DO NOT EDIT.
package provider

import (
    "database/sql"
    "github.com/labstack/echo/v4"
    "github.com/yourusername/blog-api/app/domain/post"
)

func registerPostRoutes(api *echo.Group, db *sql.DB) {
    // Create repository, service, and handler
    repo := post.NewPostRepository(db)
    svc := post.NewPostService(repo)
    handler := post.NewPostHandler(svc)

    // Register CRUD routes
    api.POST("/posts", handler.Create)
    api.GET("/posts/:id", handler.Get)
    api.GET("/posts", handler.List)
    api.PUT("/posts/:id", handler.Update)
    api.DELETE("/posts/:id", handler.Delete)
}

func registerDomainRoutes(api *echo.Group, db *sql.DB) {
    registerPostRoutes(api, db)
}
```

---

## Step 7: Run Database Migrations

Apply the generated migrations to create database tables:

```bash
./bin/api migrate
```

**Output:**
```
Applied migration: post_migration.sql
All migrations completed successfully
```

**What happened:**
- Created `posts` table with all fields
- Added indexes for `created_at` and `updated_at`
- Created `schema_migrations` table to track applied migrations

**Other migration commands:**
```bash
./bin/api migrate:up      # Apply next migration
./bin/api migrate:down    # Rollback last migration
./bin/api migrate:status  # Show migration status
```

---

## Step 8: Start Your API Server

```bash
./bin/api
```

**Output:**
```
[INFO] Initializing api application...
[INFO] Application initialized successfully
[INFO] Starting server on 0.0.0.0:8080
[INFO] Health check: http://localhost:8080/health

   ____    __
  / __/___/ /  ___
 / _// __/ _ \/ _ \
/___/\__/_//_/\___/ v4.13.4
High performance, minimalist Go web framework
https://echo.labstack.com
____________________________________O/_______
                                    O\
```

**Your API is now running!** 🎉

---

## Step 9: Test Your API

### Health Check
```bash
curl http://localhost:8080/health
```
**Response:**
```json
{
  "status": "ok",
  "app": "api"
}
```

### Create a Post
```bash
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Getting Started with GoMeta",
    "content": "This is my first blog post using GoMeta framework",
    "author": "John Doe"
  }'
```

**Response:**
```json
{
  "id": 1,
  "title": "Getting Started with GoMeta",
  "content": "This is my first blog post using GoMeta framework",
  "author": "John Doe",
  "created_at": "2025-11-06T16:00:00Z",
  "updated_at": "2025-11-06T16:00:00Z"
}
```

### List All Posts
```bash
curl http://localhost:8080/api/v1/posts
```

**Response:**
```json
[
  {
    "id": 1,
    "title": "Getting Started with GoMeta",
    "content": "This is my first blog post using GoMeta framework",
    "author": "John Doe",
    "created_at": "2025-11-06T16:00:00Z",
    "updated_at": "2025-11-06T16:00:00Z"
  }
]
```

### Get Post by ID
```bash
curl http://localhost:8080/api/v1/posts/1
```

### Update Post
```bash
curl -X PUT http://localhost:8080/api/v1/posts/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Getting Started with GoMeta - Updated",
    "content": "Updated content with more details",
    "author": "John Doe"
  }'
```

### Delete Post
```bash
curl -X DELETE http://localhost:8080/api/v1/posts/1
```

**Response:** `204 No Content`

---

## Step 10: Run Tests

GoMeta generates comprehensive tests for all endpoints:

```bash
go test ./app/domain/post -v
```

**Output:**
```
=== RUN   TestCreatePost
--- PASS: TestCreatePost (0.00s)
=== RUN   TestGetPost
--- PASS: TestGetPost (0.00s)
=== RUN   TestListPost
--- PASS: TestListPost (0.00s)
=== RUN   TestUpdatePost
--- PASS: TestUpdatePost (0.00s)
=== RUN   TestDeletePost
--- PASS: TestDeletePost (0.00s)
PASS
ok      github.com/yourusername/blog-api/app/domain/post    0.438s
```

**Run all tests:**
```bash
go test ./app/domain/... -cover
```

**Output:**
```
ok      github.com/yourusername/blog-api/app/domain/post    0.438s  coverage: 85.2%
```

---

## 📚 Understanding Generated Endpoints

For each model, GoMeta generates 5 RESTful endpoints:

| Method | Endpoint | Description | Request Body |
|--------|----------|-------------|--------------|
| `POST` | `/api/v1/posts` | Create new post | `{"title":"...","content":"...","author":"..."}` |
| `GET` | `/api/v1/posts` | List all posts | None |
| `GET` | `/api/v1/posts/:id` | Get post by ID | None |
| `PUT` | `/api/v1/posts/:id` | Update post | `{"title":"...","content":"...","author":"..."}` |
| `DELETE` | `/api/v1/posts/:id` | Delete post | None |

**Status Codes:**
- `200 OK` - Successful GET/PUT
- `201 Created` - Successful POST
- `204 No Content` - Successful DELETE
- `400 Bad Request` - Invalid input
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

---

## 🏗️ Project Structure Overview

```
blog-api/
├── app/
│   ├── domain/post/              # Generated domain code
│   │   ├── post_handler.go       # Echo HTTP handlers
│   │   ├── post_service.go       # Business logic
│   │   ├── post_repository.go    # Database operations
│   │   ├── post_dto.go           # Data transfer objects
│   │   ├── post_validator.go     # Input validation
│   │   ├── post_model.go         # Domain model
│   │   └── post_test.go          # Test suite
│   │
│   ├── lib/                      # Shared libraries
│   │   ├── database/             # Database connection
│   │   └── logger/               # Logging utilities
│   │
│   └── pkg/model/                # Your model definitions
│       └── post.go               # Post model (you edit this)
│
├── cmd/api/                      # Application entry point
│   ├── main.go                   # Starts the server
│   └── provider/
│       ├── provider.go           # Echo server setup
│       └── routes.go             # Auto-generated routes
│
├── database/
│   └── migrations/               # SQL migrations
│       └── post_migration.sql
│
├── bin/
│   └── api                       # Compiled binary
│
├── go.mod                        # Dependencies
└── gometa.yaml                   # Configuration
```

---

## 🎯 Next Steps

### Add More Models

```bash
# Create a Comment model
/path/to/gometa make model Comment

# Edit app/pkg/model/comment.go to add fields:
# - PostID (foreign key to Post)
# - Content
# - Author

# Regenerate code
/path/to/gometa compile
```

### Add Relationships

```go
// In app/pkg/model/comment.go
type Comment struct {
    ID      int64  `json:"id" db:"id"`
    PostID  int64  `json:"post_id" db:"post_id"`  // Foreign key
    Content string `json:"content" db:"content"`
    Author  string `json:"author" db:"author"`

    CreatedAt string `json:"created_at" db:"created_at"`
    UpdatedAt string `json:"updated_at" db:"updated_at"`
}
```

### Customize Handlers

After generation, you can customize handlers:

```go
// app/domain/post/post_handler.go
func (h *PostHandler) Create(c echo.Context) error {
    var req CreatePostRequest
    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{
            "error": "Invalid request body: " + err.Error(),
        })
    }

    // Add custom validation
    if len(req.Title) < 5 {
        return c.JSON(http.StatusBadRequest, map[string]string{
            "error": "Title must be at least 5 characters",
        })
    }

    post, err := h.service.Create(c, &req)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{
            "error": err.Error(),
        })
    }

    return c.JSON(http.StatusCreated, post)
}
```

### Add Authentication Middleware

```go
// app/lib/middleware/auth.go
package middleware

import (
    "github.com/labstack/echo/v4"
)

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

// In cmd/api/provider/provider.go
import "github.com/yourusername/blog-api/app/lib/middleware"

func Initialize(l *logger.Logger) (func(), error) {
    // ...
    e.Use(middleware.Auth()) // Add authentication
    // ...
}
```

### Switch to PostgreSQL

```bash
# 1. Update gometa.yaml
database:
  dialect: "postgres"

# 2. Update go.mod
go get github.com/lib/pq

# 3. Update app/lib/database/database.go
import _ "github.com/lib/pq"

func Init() error {
    dialect := "postgres"
    dsn := "postgres://user:password@localhost/dbname?sslmode=disable"
    // ...
}

# 4. Regenerate code
/path/to/gometa compile
```

---

## 🎓 Common Patterns

### Environment Variables

```bash
# Create .env file
cat > .env << EOF
PORT=3000
DB_DIALECT=sqlite3
DB_DSN=./database/blog.db
LOG_LEVEL=debug
EOF

# Load and run
export $(cat .env | xargs)
./bin/api
```

### Custom Responses

```go
type SuccessResponse struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data"`
    Message string      `json:"message"`
}

func (h *PostHandler) Create(c echo.Context) error {
    // ... creation logic ...

    return c.JSON(http.StatusCreated, SuccessResponse{
        Success: true,
        Data:    post,
        Message: "Post created successfully",
    })
}
```

### Pagination

```go
func (h *PostHandler) List(c echo.Context) error {
    page, _ := strconv.Atoi(c.QueryParam("page"))
    limit, _ := strconv.Atoi(c.QueryParam("limit"))

    if page == 0 {
        page = 1
    }
    if limit == 0 {
        limit = 10
    }

    posts, err := h.service.ListPaginated(c, page, limit)
    // ...
}
```

---

## 🐛 Troubleshooting

### Issue: Port already in use

```bash
# Find and kill process using port 8080
lsof -ti:8080 | xargs kill -9

# Or use different port
PORT=3000 ./bin/api
```

### Issue: Database locked

```bash
# Close any SQLite browser connections
# Or delete and recreate database
rm database/blog-api.db
./bin/api migrate
```

### Issue: Import cycle

```bash
# Clean and rebuild
go clean -cache
go mod tidy
/path/to/gometa compile
```

### Issue: Test failures

```bash
# Update test dependencies
go get -u github.com/stretchr/testify
go mod tidy

# Run tests with verbose output
go test ./app/domain/... -v
```

---

## 📖 Additional Resources

- **Full Documentation:** [README.md](README.md)
- **Architecture:** [ARCHITECTURE.md](../ARCHITECTURE.md)
- **API Reference:** [API_REFERENCE.md](../docs/API_REFERENCE.md)
- **Testing Guide:** [TESTING_SUMMARY.md](../TESTING_SUMMARY.md)
- **Echo Framework:** https://echo.labstack.com/

---

## 🎉 Congratulations!

You've successfully built a complete RESTful API with GoMeta! You now have:

- ✅ Working CRUD API with 5 endpoints per model
- ✅ Echo Framework integration with middleware
- ✅ Automatic route registration
- ✅ Database operations with migrations
- ✅ Complete test suite
- ✅ Production-ready code structure

**What's next?**
- Add more models and relationships
- Implement authentication and authorization
- Add custom business logic
- Deploy to production
- Build your amazing application! 🚀

---

**Questions or Issues?**
- GitHub Issues: https://github.com/kousha/gometa/issues
- Documentation: Full documentation in README.md

**Happy Coding! 🎊**
