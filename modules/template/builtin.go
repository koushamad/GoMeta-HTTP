package template

import (
	"fmt"
	"strings"
)

// BuiltinTemplates contains predefined templates for common code generation tasks
var BuiltinTemplates = map[string]string{
	"crud.handler": crudHandlerTemplate,
	"crud.service": crudServiceTemplate,
	"rest.handler": restHandlerTemplate,
	"rest.routes":  restRoutesTemplate,
	"model.struct": modelStructTemplate,
	"model.repo":   modelRepoTemplate,
	"migration.up": migrationUpTemplate,
	"test.handler": testHandlerTemplate,
}

// crudHandlerTemplate generates CRUD HTTP handlers
const crudHandlerTemplate = `package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// {{pascalCase .Name}}Handler handles CRUD operations for {{.Name}}
type {{pascalCase .Name}}Handler struct {
	service *{{pascalCase .Name}}Service
}

// New{{pascalCase .Name}}Handler creates a new {{.Name}} handler
func New{{pascalCase .Name}}Handler(service *{{pascalCase .Name}}Service) *{{pascalCase .Name}}Handler {
	return &{{pascalCase .Name}}Handler{
		service: service,
	}
}

// Create{{pascalCase .Name}} creates a new {{.Name}}
func (h *{{pascalCase .Name}}Handler) Create{{pascalCase .Name}}(w http.ResponseWriter, r *http.Request) {
	var req Create{{pascalCase .Name}}Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	{{camelCase .Name}}, err := h.service.Create(r.Context(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode({{camelCase .Name}})
}

// Get{{pascalCase .Name}} retrieves a {{.Name}} by ID
func (h *{{pascalCase .Name}}Handler) Get{{pascalCase .Name}}(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	{{camelCase .Name}}, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode({{camelCase .Name}})
}

// List{{pascalCase (pluralize .Name)}} lists all {{pluralize .Name}}
func (h *{{pascalCase .Name}}Handler) List{{pascalCase (pluralize .Name)}}(w http.ResponseWriter, r *http.Request) {
	{{camelCase (pluralize .Name)}}, err := h.service.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode({{camelCase (pluralize .Name)}})
}

// Update{{pascalCase .Name}} updates a {{.Name}}
func (h *{{pascalCase .Name}}Handler) Update{{pascalCase .Name}}(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var req Update{{pascalCase .Name}}Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	{{camelCase .Name}}, err := h.service.Update(r.Context(), id, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode({{camelCase .Name}})
}

// Delete{{pascalCase .Name}} deletes a {{.Name}}
func (h *{{pascalCase .Name}}Handler) Delete{{pascalCase .Name}}(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
`

// crudServiceTemplate generates CRUD service layer
const crudServiceTemplate = `package services

import (
	"context"
	"fmt"
)

// {{pascalCase .Name}}Service handles business logic for {{pluralize .Name}}
type {{pascalCase .Name}}Service struct {
	repo *{{pascalCase .Name}}Repository
}

// New{{pascalCase .Name}}Service creates a new {{.Name}} service
func New{{pascalCase .Name}}Service(repo *{{pascalCase .Name}}Repository) *{{pascalCase .Name}}Service {
	return &{{pascalCase .Name}}Service{
		repo: repo,
	}
}

// Create creates a new {{.Name}}
func (s *{{pascalCase .Name}}Service) Create(ctx context.Context, req *Create{{pascalCase .Name}}Request) (*{{pascalCase .Name}}, error) {
	{{camelCase .Name}} := &{{pascalCase .Name}}{
		// Map request fields to model
	}

	if err := s.repo.Create(ctx, {{camelCase .Name}}); err != nil {
		return nil, fmt.Errorf("failed to create {{.Name}}: %w", err)
	}

	return {{camelCase .Name}}, nil
}

// GetByID retrieves a {{.Name}} by ID
func (s *{{pascalCase .Name}}Service) GetByID(ctx context.Context, id int64) (*{{pascalCase .Name}}, error) {
	{{camelCase .Name}}, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get {{.Name}}: %w", err)
	}
	return {{camelCase .Name}}, nil
}

// List retrieves all {{pluralize .Name}}
func (s *{{pascalCase .Name}}Service) List(ctx context.Context) ([]*{{pascalCase .Name}}, error) {
	{{camelCase (pluralize .Name)}}, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list {{pluralize .Name}}: %w", err)
	}
	return {{camelCase (pluralize .Name)}}, nil
}

// Update updates a {{.Name}}
func (s *{{pascalCase .Name}}Service) Update(ctx context.Context, id int64, req *Update{{pascalCase .Name}}Request) (*{{pascalCase .Name}}, error) {
	{{camelCase .Name}}, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get {{.Name}}: %w", err)
	}

	// Update fields from request

	if err := s.repo.Update(ctx, {{camelCase .Name}}); err != nil {
		return nil, fmt.Errorf("failed to update {{.Name}}: %w", err)
	}

	return {{camelCase .Name}}, nil
}

// Delete deletes a {{.Name}}
func (s *{{pascalCase .Name}}Service) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete {{.Name}}: %w", err)
	}
	return nil
}
`

// restHandlerTemplate generates REST API handlers
const restHandlerTemplate = `package handlers

import (
	"encoding/json"
	"net/http"
)

// {{pascalCase .Name}}RESTHandler handles REST API operations for {{.Name}}
type {{pascalCase .Name}}RESTHandler struct {
	service *{{pascalCase .Name}}Service
}

// New{{pascalCase .Name}}RESTHandler creates a new REST handler
func New{{pascalCase .Name}}RESTHandler(service *{{pascalCase .Name}}Service) *{{pascalCase .Name}}RESTHandler {
	return &{{pascalCase .Name}}RESTHandler{
		service: service,
	}
}

// ServeHTTP implements http.Handler interface
func (h *{{pascalCase .Name}}RESTHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.handleGet(w, r)
	case http.MethodPost:
		h.handlePost(w, r)
	case http.MethodPut:
		h.handlePut(w, r)
	case http.MethodDelete:
		h.handleDelete(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *{{pascalCase .Name}}RESTHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	// Implementation
}

func (h *{{pascalCase .Name}}RESTHandler) handlePost(w http.ResponseWriter, r *http.Request) {
	// Implementation
}

func (h *{{pascalCase .Name}}RESTHandler) handlePut(w http.ResponseWriter, r *http.Request) {
	// Implementation
}

func (h *{{pascalCase .Name}}RESTHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	// Implementation
}
`

// restRoutesTemplate generates REST route definitions
const restRoutesTemplate = `package routes

import (
	"github.com/gorilla/mux"
)

// Register{{pascalCase .Name}}Routes registers REST routes for {{.Name}}
func Register{{pascalCase .Name}}Routes(router *mux.Router, handler *{{pascalCase .Name}}Handler) {
	// API v1 routes
	v1 := router.PathPrefix("/api/v1").Subrouter()

	// {{pascalCase .Name}} routes
	v1.HandleFunc("/{{kebabCase (pluralize .Name)}}", handler.List{{pascalCase (pluralize .Name)}}).Methods("GET")
	v1.HandleFunc("/{{kebabCase (pluralize .Name)}}", handler.Create{{pascalCase .Name}}).Methods("POST")
	v1.HandleFunc("/{{kebabCase (pluralize .Name)}}/{id}", handler.Get{{pascalCase .Name}}).Methods("GET")
	v1.HandleFunc("/{{kebabCase (pluralize .Name)}}/{id}", handler.Update{{pascalCase .Name}}).Methods("PUT")
	v1.HandleFunc("/{{kebabCase (pluralize .Name)}}/{id}", handler.Delete{{pascalCase .Name}}).Methods("DELETE")
}
`

// modelStructTemplate generates model structs
const modelStructTemplate = `package models

import "time"

// {{pascalCase .Name}} represents a {{.Name}} entity
type {{pascalCase .Name}} struct {
	ID        int64     {{structTag (dict "json" "id" "db" "id")}}
	CreatedAt time.Time {{structTag (dict "json" "created_at" "db" "created_at")}}
	UpdatedAt time.Time {{structTag (dict "json" "updated_at" "db" "updated_at")}}
{{range .Fields}}
	{{pascalCase .Name}} {{goType .Type}} {{structTag (dict "json" (snakeCase .Name) "db" (snakeCase .Name))}}
{{end}}
}

// Create{{pascalCase .Name}}Request is the request payload for creating a {{.Name}}
type Create{{pascalCase .Name}}Request struct {
{{range .Fields}}
	{{pascalCase .Name}} {{goType .Type}} {{jsonTag .Name true}}
{{end}}
}

// Update{{pascalCase .Name}}Request is the request payload for updating a {{.Name}}
type Update{{pascalCase .Name}}Request struct {
{{range .Fields}}
	{{pascalCase .Name}} {{goType .Type}} {{jsonTag .Name true}}
{{end}}
}
`

// modelRepoTemplate generates repository layer
const modelRepoTemplate = `package repositories

import (
	"context"
	"database/sql"
	"fmt"
)

// {{pascalCase .Name}}Repository handles database operations for {{pluralize .Name}}
type {{pascalCase .Name}}Repository struct {
	db *sql.DB
}

// New{{pascalCase .Name}}Repository creates a new repository
func New{{pascalCase .Name}}Repository(db *sql.DB) *{{pascalCase .Name}}Repository {
	return &{{pascalCase .Name}}Repository{
		db: db,
	}
}

// Create creates a new {{.Name}}
func (r *{{pascalCase .Name}}Repository) Create(ctx context.Context, {{camelCase .Name}} *{{pascalCase .Name}}) error {
	query := ` + "`" + `
		INSERT INTO {{snakeCase (pluralize .Name)}} (created_at, updated_at)
		VALUES ($1, $2)
		RETURNING id
	` + "`" + `

	err := r.db.QueryRowContext(ctx, query, {{camelCase .Name}}.CreatedAt, {{camelCase .Name}}.UpdatedAt).Scan(&{{camelCase .Name}}.ID)
	if err != nil {
		return fmt.Errorf("failed to create {{.Name}}: %w", err)
	}

	return nil
}

// GetByID retrieves a {{.Name}} by ID
func (r *{{pascalCase .Name}}Repository) GetByID(ctx context.Context, id int64) (*{{pascalCase .Name}}, error) {
	query := ` + "`" + `
		SELECT id, created_at, updated_at
		FROM {{snakeCase (pluralize .Name)}}
		WHERE id = $1
	` + "`" + `

	{{camelCase .Name}} := &{{pascalCase .Name}}{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&{{camelCase .Name}}.ID,
		&{{camelCase .Name}}.CreatedAt,
		&{{camelCase .Name}}.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("{{.Name}} not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get {{.Name}}: %w", err)
	}

	return {{camelCase .Name}}, nil
}

// List retrieves all {{pluralize .Name}}
func (r *{{pascalCase .Name}}Repository) List(ctx context.Context) ([]*{{pascalCase .Name}}, error) {
	query := ` + "`" + `
		SELECT id, created_at, updated_at
		FROM {{snakeCase (pluralize .Name)}}
		ORDER BY created_at DESC
	` + "`" + `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list {{pluralize .Name}}: %w", err)
	}
	defer rows.Close()

	{{camelCase (pluralize .Name)}} := make([]*{{pascalCase .Name}}, 0)
	for rows.Next() {
		{{camelCase .Name}} := &{{pascalCase .Name}}{}
		if err := rows.Scan(&{{camelCase .Name}}.ID, &{{camelCase .Name}}.CreatedAt, &{{camelCase .Name}}.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan {{.Name}}: %w", err)
		}
		{{camelCase (pluralize .Name)}} = append({{camelCase (pluralize .Name)}}, {{camelCase .Name}})
	}

	return {{camelCase (pluralize .Name)}}, nil
}

// Update updates a {{.Name}}
func (r *{{pascalCase .Name}}Repository) Update(ctx context.Context, {{camelCase .Name}} *{{pascalCase .Name}}) error {
	query := ` + "`" + `
		UPDATE {{snakeCase (pluralize .Name)}}
		SET updated_at = $1
		WHERE id = $2
	` + "`" + `

	_, err := r.db.ExecContext(ctx, query, {{camelCase .Name}}.UpdatedAt, {{camelCase .Name}}.ID)
	if err != nil {
		return fmt.Errorf("failed to update {{.Name}}: %w", err)
	}

	return nil
}

// Delete deletes a {{.Name}}
func (r *{{pascalCase .Name}}Repository) Delete(ctx context.Context, id int64) error {
	query := ` + "`" + `DELETE FROM {{snakeCase (pluralize .Name)}} WHERE id = $1` + "`" + `

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete {{.Name}}: %w", err)
	}

	return nil
}
`

// migrationUpTemplate generates database migration
const migrationUpTemplate = `-- Migration: Create {{snakeCase (pluralize .Name)}} table

CREATE TABLE IF NOT EXISTS {{snakeCase (pluralize .Name)}} (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
{{range .Fields}},
    {{snakeCase .Name}} {{.DBType}} {{if .Required}}NOT NULL{{end}}
{{end}}
);

-- Indexes
CREATE INDEX idx_{{snakeCase (pluralize .Name)}}_created_at ON {{snakeCase (pluralize .Name)}} (created_at);

-- Comments
COMMENT ON TABLE {{snakeCase (pluralize .Name)}} IS '{{.Description}}';
`

// testHandlerTemplate generates handler tests
const testHandlerTemplate = `package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func Test{{pascalCase .Name}}Handler_Create{{pascalCase .Name}}(t *testing.T) {
	// Setup
	service := &Mock{{pascalCase .Name}}Service{}
	handler := New{{pascalCase .Name}}Handler(service)

	req := Create{{pascalCase .Name}}Request{
		// Add test data
	}

	body, _ := json.Marshal(req)
	r := httptest.NewRequest("POST", "/{{kebabCase (pluralize .Name)}}", bytes.NewReader(body))
	w := httptest.NewRecorder()

	// Execute
	handler.Create{{pascalCase .Name}}(w, r)

	// Assert
	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
}

func Test{{pascalCase .Name}}Handler_Get{{pascalCase .Name}}(t *testing.T) {
	// Setup
	service := &Mock{{pascalCase .Name}}Service{}
	handler := New{{pascalCase .Name}}Handler(service)

	r := httptest.NewRequest("GET", "/{{kebabCase (pluralize .Name)}}/1", nil)
	w := httptest.NewRecorder()

	// Execute
	handler.Get{{pascalCase .Name}}(w, r)

	// Assert
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}
`

// RegisterBuiltinTemplates registers all built-in templates with a registry
func RegisterBuiltinTemplates(registry *Registry) error {
	for name, content := range BuiltinTemplates {
		// Extract category from name (e.g., "crud.handler" -> "crud")
		category := ""
		if idx := strings.Index(name, "."); idx != -1 {
			category = name[:idx]
		}

		if category != "" {
			if err := registry.RegisterWithCategory(name, content, category); err != nil {
				return fmt.Errorf("failed to register builtin template '%s': %w", name, err)
			}
		} else {
			if err := registry.Register(name, content); err != nil {
				return fmt.Errorf("failed to register builtin template '%s': %w", name, err)
			}
		}
	}

	return nil
}
