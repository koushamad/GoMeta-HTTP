# REST API Generation Guide

**Last Updated**: November 10, 2025

## Overview

GoMeta automatically generates production-ready REST API code from your model definitions. This guide covers how to generate HTTP handlers, routes, middleware, and complete CRUD operations.

## Table of Contents

1. [Quick Start](#quick-start)
2. [Model Annotations](#model-annotations)
3. [Generated Components](#generated-components)
4. [CRUD Operations](#crud-operations)
5. [Custom Endpoints](#custom-endpoints)
6. [Request/Response Handling](#requestresponse-handling)
7. [Validation](#validation)
8. [Error Handling](#error-handling)
9. [Middleware](#middleware)
10. [Testing Generated APIs](#testing-generated-apis)
11. [Best Practices](#best-practices)

---

## Quick Start

### Step 1: Define Your Model

Create a model file with API annotations:

```go
package models

// User represents a user in the system
// @gometa:api endpoints=crud
// @gometa:api base_path=/api/v1/users
type User struct {
    // @gometa:field readonly
    ID int64 `json:"id" gometa:"primary_key"`

    // @gometa:field required min=3 max=50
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

### Step 2: Generate Code

```bash
gometa generate
```

### Step 3: Run Your API

```bash
go run main.go serve --port 8080
```

Your REST API is now available at `http://localhost:8080/api/v1/users`

---

## Model Annotations

### API-Level Annotations

Control overall API generation behavior:

```go
// @gometa:api endpoints=crud          // Generate all CRUD endpoints
// @gometa:api base_path=/api/v1/posts // Base URL path
// @gometa:api auth=required            // Require authentication
// @gometa:api rate_limit=100           // Requests per minute
type Post struct {
    // fields...
}
```

**Available API Annotations**:

| Annotation | Values | Description |
|------------|--------|-------------|
| `endpoints` | `crud`, `read`, `create`, `update`, `delete` | Which endpoints to generate |
| `base_path` | `/path/to/resource` | Base URL path for endpoints |
| `auth` | `required`, `optional`, `none` | Authentication requirement |
| `rate_limit` | Integer | Max requests per minute |
| `cache` | `true`, `false` | Enable response caching |

### Endpoint Selection

Generate specific endpoints only:

```go
// Only read operations (GET list, GET by ID)
// @gometa:api endpoints=read
type Post struct { }

// Only create and update
// @gometa:api endpoints=create,update
type Post struct { }

// All CRUD operations
// @gometa:api endpoints=crud
type Post struct { }
```

### Field-Level Annotations

Control how fields appear in API responses:

```go
type User struct {
    // @gometa:field readonly  // Never accept in requests
    ID int64 `json:"id"`

    // @gometa:field required  // Must be provided in requests
    Username string `json:"username"`

    // @gometa:field writeonly  // Never return in responses
    Password string `json:"password,omitempty"`

    // @gometa:field computed  // Calculated, not stored
    FullName string `json:"full_name"`

    // @gometa:field default=active  // Default value if not provided
    Status string `json:"status"`
}
```

---

## Generated Components

### What Gets Generated

For each model with API annotations, GoMeta generates:

```
generated/
├── handlers/
│   └── user_handler.go          # HTTP handlers
├── services/
│   └── user_service.go          # Business logic layer
├── repositories/
│   └── user_repository.go       # Data access layer
├── dto/
│   ├── user_request.go          # Request DTOs
│   └── user_response.go         # Response DTOs
├── validators/
│   └── user_validator.go        # Input validation
├── routes/
│   └── user_routes.go           # Route registration
└── middleware/
    └── user_middleware.go       # Custom middleware
```

### Handler Structure

Generated handlers follow a clean architecture pattern:

```go
package handlers

type UserHandler struct {
    service *services.UserService
    logger  *slog.Logger
}

func NewUserHandler(service *services.UserService, logger *slog.Logger) *UserHandler {
    return &UserHandler{
        service: service,
        logger:  logger,
    }
}

// List returns all users (GET /users)
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
    users, err := h.service.List(r.Context())
    if err != nil {
        h.handleError(w, err)
        return
    }

    h.respondJSON(w, http.StatusOK, users)
}

// Get returns a single user (GET /users/:id)
func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    user, err := h.service.Get(r.Context(), id)
    if err != nil {
        h.handleError(w, err)
        return
    }

    h.respondJSON(w, http.StatusOK, user)
}

// Create creates a new user (POST /users)
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req dto.CreateUserRequest
    if err := h.decodeJSON(r, &req); err != nil {
        h.respondError(w, http.StatusBadRequest, "invalid request body")
        return
    }

    user, err := h.service.Create(r.Context(), &req)
    if err != nil {
        h.handleError(w, err)
        return
    }

    h.respondJSON(w, http.StatusCreated, user)
}

// Update updates an existing user (PUT /users/:id)
func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")

    var req dto.UpdateUserRequest
    if err := h.decodeJSON(r, &req); err != nil {
        h.respondError(w, http.StatusBadRequest, "invalid request body")
        return
    }

    user, err := h.service.Update(r.Context(), id, &req)
    if err != nil {
        h.handleError(w, err)
        return
    }

    h.respondJSON(w, http.StatusOK, user)
}

// Delete deletes a user (DELETE /users/:id)
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")

    if err := h.service.Delete(r.Context(), id); err != nil {
        h.handleError(w, err)
        return
    }

    w.WriteHeader(http.StatusNoContent)
}
```

### Route Registration

Routes are automatically registered:

```go
package routes

func RegisterUserRoutes(r chi.Router, handler *handlers.UserHandler) {
    r.Route("/api/v1/users", func(r chi.Router) {
        r.Get("/", handler.List)           // GET /api/v1/users
        r.Post("/", handler.Create)        // POST /api/v1/users
        r.Get("/{id}", handler.Get)        // GET /api/v1/users/:id
        r.Put("/{id}", handler.Update)     // PUT /api/v1/users/:id
        r.Delete("/{id}", handler.Delete)  // DELETE /api/v1/users/:id
    })
}
```

---

## CRUD Operations

### List (GET /resource)

**Request**:
```bash
curl http://localhost:8080/api/v1/users
```

**Response**:
```json
{
  "data": [
    {
      "id": 1,
      "username": "john",
      "email": "john@example.com",
      "created_at": "2025-11-10T10:00:00Z"
    },
    {
      "id": 2,
      "username": "jane",
      "email": "jane@example.com",
      "created_at": "2025-11-10T11:00:00Z"
    }
  ],
  "total": 2,
  "page": 1,
  "per_page": 20
}
```

### Get (GET /resource/:id)

**Request**:
```bash
curl http://localhost:8080/api/v1/users/1
```

**Response**:
```json
{
  "id": 1,
  "username": "john",
  "email": "john@example.com",
  "created_at": "2025-11-10T10:00:00Z",
  "updated_at": "2025-11-10T10:00:00Z"
}
```

### Create (POST /resource)

**Request**:
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice",
    "email": "alice@example.com",
    "password": "secure123"
  }'
```

**Response**:
```json
{
  "id": 3,
  "username": "alice",
  "email": "alice@example.com",
  "created_at": "2025-11-10T12:00:00Z",
  "updated_at": "2025-11-10T12:00:00Z"
}
```

### Update (PUT /resource/:id)

**Request**:
```bash
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_updated",
    "email": "john.doe@example.com"
  }'
```

**Response**:
```json
{
  "id": 1,
  "username": "john_updated",
  "email": "john.doe@example.com",
  "created_at": "2025-11-10T10:00:00Z",
  "updated_at": "2025-11-10T12:30:00Z"
}
```

### Delete (DELETE /resource/:id)

**Request**:
```bash
curl -X DELETE http://localhost:8080/api/v1/users/1
```

**Response**: 204 No Content (empty body)

---

## Custom Endpoints

### Adding Custom Methods

You can extend generated handlers with custom methods:

```go
// In your handlers/user_handler_custom.go

// Search performs a custom search (GET /users/search)
func (h *UserHandler) Search(w http.ResponseWriter, r *http.Request) {
    query := r.URL.Query().Get("q")
    users, err := h.service.Search(r.Context(), query)
    if err != nil {
        h.handleError(w, err)
        return
    }

    h.respondJSON(w, http.StatusOK, users)
}

// BatchCreate creates multiple users (POST /users/batch)
func (h *UserHandler) BatchCreate(w http.ResponseWriter, r *http.Request) {
    var req []dto.CreateUserRequest
    if err := h.decodeJSON(r, &req); err != nil {
        h.respondError(w, http.StatusBadRequest, "invalid request body")
        return
    }

    users, err := h.service.BatchCreate(r.Context(), req)
    if err != nil {
        h.handleError(w, err)
        return
    }

    h.respondJSON(w, http.StatusCreated, users)
}
```

### Registering Custom Routes

```go
package routes

func RegisterUserRoutes(r chi.Router, handler *handlers.UserHandler) {
    r.Route("/api/v1/users", func(r chi.Router) {
        // Standard CRUD (generated)
        r.Get("/", handler.List)
        r.Post("/", handler.Create)
        r.Get("/{id}", handler.Get)
        r.Put("/{id}", handler.Update)
        r.Delete("/{id}", handler.Delete)

        // Custom endpoints (your code)
        r.Get("/search", handler.Search)
        r.Post("/batch", handler.BatchCreate)
    })
}
```

---

## Request/Response Handling

### Request DTOs

Generated request DTOs include validation:

```go
package dto

type CreateUserRequest struct {
    Username string `json:"username" validate:"required,min=3,max=50"`
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
}

type UpdateUserRequest struct {
    Username *string `json:"username,omitempty" validate:"omitempty,min=3,max=50"`
    Email    *string `json:"email,omitempty" validate:"omitempty,email"`
}
```

### Response DTOs

Response DTOs exclude sensitive fields:

```go
package dto

type UserResponse struct {
    ID        int64  `json:"id"`
    Username  string `json:"username"`
    Email     string `json:"email"`
    CreatedAt string `json:"created_at"`
    UpdatedAt string `json:"updated_at"`
    // Password is excluded (writeonly field)
}
```

### Pagination

List endpoints support pagination:

**Request**:
```bash
curl "http://localhost:8080/api/v1/users?page=2&per_page=10"
```

**Response**:
```json
{
  "data": [...],
  "page": 2,
  "per_page": 10,
  "total": 45,
  "total_pages": 5
}
```

### Filtering

Filter results with query parameters:

**Request**:
```bash
curl "http://localhost:8080/api/v1/users?status=active&role=admin"
```

Generated handlers automatically apply filters based on query params.

### Sorting

Sort results:

**Request**:
```bash
curl "http://localhost:8080/api/v1/users?sort=created_at&order=desc"
```

---

## Validation

### Built-in Validation

Generated validators use `go-playground/validator`:

```go
package validators

import "github.com/go-playground/validator/v10"

type UserValidator struct {
    validate *validator.Validate
}

func NewUserValidator() *UserValidator {
    return &UserValidator{
        validate: validator.New(),
    }
}

func (v *UserValidator) ValidateCreate(req *dto.CreateUserRequest) error {
    return v.validate.Struct(req)
}

func (v *UserValidator) ValidateUpdate(req *dto.UpdateUserRequest) error {
    return v.validate.Struct(req)
}
```

### Validation Tags

Use struct tags for validation rules:

```go
type CreateUserRequest struct {
    Username string `validate:"required,min=3,max=50,alphanum"`
    Email    string `validate:"required,email"`
    Age      int    `validate:"gte=18,lte=120"`
    Website  string `validate:"omitempty,url"`
}
```

**Common Validators**:
- `required` - Field must be present
- `min=X`, `max=X` - Length/value constraints
- `email` - Valid email format
- `url` - Valid URL format
- `alphanum` - Alphanumeric only
- `gte=X`, `lte=X` - Greater/less than or equal

### Custom Validation

Add custom validation logic:

```go
func (v *UserValidator) ValidateCreate(req *dto.CreateUserRequest) error {
    // Built-in validation
    if err := v.validate.Struct(req); err != nil {
        return err
    }

    // Custom business rules
    if req.Username == "admin" {
        return errors.New("'admin' username is reserved")
    }

    if strings.Contains(req.Email, "temp") {
        return errors.New("temporary email addresses not allowed")
    }

    return nil
}
```

---

## Error Handling

### Standard Error Responses

All errors return consistent JSON:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": {
      "username": "must be at least 3 characters",
      "email": "invalid email format"
    }
  }
}
```

### HTTP Status Codes

Generated handlers use appropriate status codes:

| Status | Code | Use Case |
|--------|------|----------|
| 200 OK | Success | Successful GET, PUT |
| 201 Created | Success | Successful POST |
| 204 No Content | Success | Successful DELETE |
| 400 Bad Request | Client Error | Invalid input |
| 401 Unauthorized | Client Error | Missing authentication |
| 403 Forbidden | Client Error | Insufficient permissions |
| 404 Not Found | Client Error | Resource doesn't exist |
| 422 Unprocessable Entity | Client Error | Validation failed |
| 500 Internal Server Error | Server Error | Unexpected error |

### Error Handling in Handlers

```go
func (h *UserHandler) handleError(w http.ResponseWriter, err error) {
    switch {
    case errors.Is(err, sql.ErrNoRows):
        h.respondError(w, http.StatusNotFound, "user not found")

    case errors.Is(err, validation.ErrValidation):
        h.respondError(w, http.StatusUnprocessableEntity, err.Error())

    case errors.Is(err, auth.ErrUnauthorized):
        h.respondError(w, http.StatusUnauthorized, "unauthorized")

    default:
        h.logger.Error("internal error", "error", err)
        h.respondError(w, http.StatusInternalServerError, "internal server error")
    }
}
```

---

## Middleware

### Generated Middleware

GoMeta generates middleware for common concerns:

```go
// Logging middleware
func LoggingMiddleware(logger *slog.Logger) func(next http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()

            next.ServeHTTP(w, r)

            logger.Info("request",
                "method", r.Method,
                "path", r.URL.Path,
                "duration", time.Since(start),
            )
        })
    }
}

// CORS middleware
func CORSMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }

        next.ServeHTTP(w, r)
    })
}
```

### Applying Middleware

```go
func main() {
    r := chi.NewRouter()

    // Global middleware
    r.Use(middleware.LoggingMiddleware(logger))
    r.Use(middleware.CORSMiddleware)
    r.Use(middleware.RecoveryMiddleware)

    // Per-route middleware
    r.Route("/api/v1/users", func(r chi.Router) {
        r.Use(middleware.AuthMiddleware)  // Only for /users
        RegisterUserRoutes(r, userHandler)
    })

    http.ListenAndServe(":8080", r)
}
```

---

## Testing Generated APIs

### Integration Tests

```go
package handlers_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestUserHandler_Create(t *testing.T) {
    // Setup
    handler := setupTestHandler(t)

    // Create request
    req := dto.CreateUserRequest{
        Username: "testuser",
        Email:    "test@example.com",
        Password: "password123",
    }
    body, _ := json.Marshal(req)

    // Make request
    w := httptest.NewRecorder()
    r := httptest.NewRequest("POST", "/api/v1/users", bytes.NewReader(body))
    r.Header.Set("Content-Type", "application/json")

    handler.Create(w, r)

    // Assert response
    if w.Code != http.StatusCreated {
        t.Errorf("expected status 201, got %d", w.Code)
    }

    var resp dto.UserResponse
    json.NewDecoder(w.Body).Decode(&resp)

    if resp.Username != req.Username {
        t.Errorf("expected username %s, got %s", req.Username, resp.Username)
    }
}
```

### End-to-End Tests

```bash
# Start server
go run main.go serve &

# Run E2E tests
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"username":"test","email":"test@example.com","password":"pass123"}'

# Verify response
# ...
```

---

## Best Practices

### 1. Use DTOs for All Requests/Responses

Never expose database models directly in APIs.

### 2. Validate All Input

Always validate request data before processing.

### 3. Use Appropriate HTTP Methods

- GET for reads
- POST for creates
- PUT for full updates
- PATCH for partial updates
- DELETE for deletions

### 4. Version Your APIs

Use versioned paths: `/api/v1/users`, `/api/v2/users`

### 5. Implement Pagination

Always paginate list endpoints to prevent performance issues.

### 6. Document Your APIs

Use OpenAPI/Swagger for API documentation.

### 7. Use Middleware for Cross-Cutting Concerns

Authentication, logging, CORS, etc. should be middleware.

### 8. Handle Errors Consistently

Return standardized error responses with appropriate status codes.

### 9. Test All Endpoints

Write integration tests for all generated endpoints.

### 10. Monitor Your APIs

Add logging and metrics to track API usage and performance.

---

## Related Documentation

- [YAML Configuration Guide](./yaml-configuration.md)
- [Database Migrations Guide](./database-migrations.md)
- [Authentication Guide](./authentication.md)
- [Troubleshooting Guide](./troubleshooting.md)

---

**Last Updated**: November 10, 2025
**GoMeta Version**: 0.1.0+
