package template

import (
	"github.com/kousha/gometa/errors"
)

// BuiltinTemplates contains predefined templates for common code generation tasks
var BuiltinTemplates = map[string]string{
	"handler":    crudHandlerTemplate,
	"service":    crudServiceTemplate,
	"model":      modelStructTemplate,
	"repository": modelRepoTemplate,
	"migration":  migrationUpTemplate,
	"test":       testHandlerTemplate,
	"dto":        dtoTemplate,
	"validator":  validatorTemplate,
}

// crudHandlerTemplate generates CRUD HTTP handlers using Echo Framework
const crudHandlerTemplate = `package {{snakeCase .Struct.Name}}

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

// {{pascalCase .Struct.Name}}Service interface for business logic
type {{pascalCase .Struct.Name}}Service interface {
	Create(c echo.Context, req *Create{{pascalCase .Struct.Name}}Request) (*{{pascalCase .Struct.Name}}Response, error)
	GetByID(c echo.Context, id int64) (*{{pascalCase .Struct.Name}}Response, error)
	List(c echo.Context) ([]*{{pascalCase .Struct.Name}}Response, error)
	Update(c echo.Context, id int64, req *Update{{pascalCase .Struct.Name}}Request) (*{{pascalCase .Struct.Name}}Response, error)
	Delete(c echo.Context, id int64) error
}

// {{pascalCase .Struct.Name}}Handler handles CRUD operations for {{.Struct.Name}}
type {{pascalCase .Struct.Name}}Handler struct {
	service {{pascalCase .Struct.Name}}Service
}

// New{{pascalCase .Struct.Name}}Handler creates a new {{.Struct.Name}} handler
func New{{pascalCase .Struct.Name}}Handler(service {{pascalCase .Struct.Name}}Service) *{{pascalCase .Struct.Name}}Handler {
	return &{{pascalCase .Struct.Name}}Handler{
		service: service,
	}
}

// Create creates a new {{.Struct.Name}}
// @Summary Create a new {{.Struct.Name}}
// @Tags {{pluralize .Struct.Name}}
// @Accept json
// @Produce json
// @Param body body Create{{pascalCase .Struct.Name}}Request true "{{.Struct.Name}} data"
// @Success 201 {object} {{pascalCase .Struct.Name}}Response
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /{{kebabCase (pluralize .Struct.Name)}} [post]
func (h *{{pascalCase .Struct.Name}}Handler) Create(c echo.Context) error {
	var req Create{{pascalCase .Struct.Name}}Request
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body: " + err.Error(),
		})
	}

	{{camelCase .Struct.Name}}, err := h.service.Create(c, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, {{camelCase .Struct.Name}})
}

// Get retrieves a {{.Struct.Name}} by ID
// @Summary Get {{.Struct.Name}} by ID
// @Tags {{pluralize .Struct.Name}}
// @Produce json
// @Param id path int true "{{.Struct.Name}} ID"
// @Success 200 {object} {{pascalCase .Struct.Name}}Response
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /{{kebabCase (pluralize .Struct.Name)}}/:id [get]
func (h *{{pascalCase .Struct.Name}}Handler) Get(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid ID format",
		})
	}

	{{camelCase .Struct.Name}}, err := h.service.GetByID(c, id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, {{camelCase .Struct.Name}})
}

// List lists all {{pluralize .Struct.Name}}
// @Summary List all {{pluralize .Struct.Name}}
// @Tags {{pluralize .Struct.Name}}
// @Produce json
// @Success 200 {array} {{pascalCase .Struct.Name}}Response
// @Failure 500 {object} map[string]string
// @Router /{{kebabCase (pluralize .Struct.Name)}} [get]
func (h *{{pascalCase .Struct.Name}}Handler) List(c echo.Context) error {
	{{camelCase (pluralize .Struct.Name)}}, err := h.service.List(c)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, {{camelCase (pluralize .Struct.Name)}})
}

// Update updates a {{.Struct.Name}}
// @Summary Update {{.Struct.Name}}
// @Tags {{pluralize .Struct.Name}}
// @Accept json
// @Produce json
// @Param id path int true "{{.Struct.Name}} ID"
// @Param body body Update{{pascalCase .Struct.Name}}Request true "{{.Struct.Name}} data"
// @Success 200 {object} {{pascalCase .Struct.Name}}Response
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /{{kebabCase (pluralize .Struct.Name)}}/:id [put]
func (h *{{pascalCase .Struct.Name}}Handler) Update(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid ID format",
		})
	}

	var req Update{{pascalCase .Struct.Name}}Request
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body: " + err.Error(),
		})
	}

	{{camelCase .Struct.Name}}, err := h.service.Update(c, id, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, {{camelCase .Struct.Name}})
}

// Delete deletes a {{.Struct.Name}}
// @Summary Delete {{.Struct.Name}}
// @Tags {{pluralize .Struct.Name}}
// @Param id path int true "{{.Struct.Name}} ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /{{kebabCase (pluralize .Struct.Name)}}/:id [delete]
func (h *{{pascalCase .Struct.Name}}Handler) Delete(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid ID format",
		})
	}

	if err := h.service.Delete(c, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.NoContent(http.StatusNoContent)
}
`

// crudServiceTemplate generates CRUD service layer
const crudServiceTemplate = `package {{snakeCase .Struct.Name}}

import (
	"fmt"

	"github.com/labstack/echo/v4"
)

// {{camelCase .Struct.Name}}ServiceImpl implements {{pascalCase .Struct.Name}}Service interface
type {{camelCase .Struct.Name}}ServiceImpl struct {
	repo {{pascalCase .Struct.Name}}Repository
}

// {{pascalCase .Struct.Name}}Repository interface for data access
type {{pascalCase .Struct.Name}}Repository interface {
	Create(c echo.Context, req *Create{{pascalCase .Struct.Name}}Request) (int64, error)
	GetByID(c echo.Context, id int64) (*{{pascalCase .Struct.Name}}Response, error)
	List(c echo.Context) ([]*{{pascalCase .Struct.Name}}Response, error)
	Update(c echo.Context, id int64, req *Update{{pascalCase .Struct.Name}}Request) error
	Delete(c echo.Context, id int64) error
}

// New{{pascalCase .Struct.Name}}Service creates a new {{.Struct.Name}} service
func New{{pascalCase .Struct.Name}}Service(repo {{pascalCase .Struct.Name}}Repository) {{pascalCase .Struct.Name}}Service {
	return &{{camelCase .Struct.Name}}ServiceImpl{
		repo: repo,
	}
}

// Create creates a new {{.Struct.Name}}
func (s *{{camelCase .Struct.Name}}ServiceImpl) Create(c echo.Context, req *Create{{pascalCase .Struct.Name}}Request) (*{{pascalCase .Struct.Name}}Response, error) {
	id, err := s.repo.Create(c, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create {{.Struct.Name}}: %w", err)
	}

	return s.repo.GetByID(c, id)
}

// GetByID retrieves a {{.Struct.Name}} by ID
func (s *{{camelCase .Struct.Name}}ServiceImpl) GetByID(c echo.Context, id int64) (*{{pascalCase .Struct.Name}}Response, error) {
	{{camelCase .Struct.Name}}, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get {{.Struct.Name}}: %w", err)
	}
	return {{camelCase .Struct.Name}}, nil
}

// List retrieves all {{pluralize .Struct.Name}}
func (s *{{camelCase .Struct.Name}}ServiceImpl) List(c echo.Context) ([]*{{pascalCase .Struct.Name}}Response, error) {
	{{camelCase (pluralize .Struct.Name)}}, err := s.repo.List(c)
	if err != nil {
		return nil, fmt.Errorf("failed to list {{pluralize .Struct.Name}}: %w", err)
	}
	return {{camelCase (pluralize .Struct.Name)}}, nil
}

// Update updates a {{.Struct.Name}}
func (s *{{camelCase .Struct.Name}}ServiceImpl) Update(c echo.Context, id int64, req *Update{{pascalCase .Struct.Name}}Request) (*{{pascalCase .Struct.Name}}Response, error) {
	if err := s.repo.Update(c, id, req); err != nil {
		return nil, fmt.Errorf("failed to update {{.Struct.Name}}: %w", err)
	}

	return s.repo.GetByID(c, id)
}

// Delete deletes a {{.Struct.Name}}
func (s *{{camelCase .Struct.Name}}ServiceImpl) Delete(c echo.Context, id int64) error {
	if err := s.repo.Delete(c, id); err != nil {
		return fmt.Errorf("failed to delete {{.Struct.Name}}: %w", err)
	}
	return nil
}
`

// restHandlerTemplate generates REST API handlers
//
//nolint:unused // TODO: Implement REST handler generation in future PR
const restHandlerTemplate = `package handlers

import (
	"encoding/json"
	"net/http"
)

// {{pascalCase .Struct.Name}}RESTHandler handles REST API operations for {{.Struct.Name}}
type {{pascalCase .Struct.Name}}RESTHandler struct {
	service *{{pascalCase .Struct.Name}}Service
}

// New{{pascalCase .Struct.Name}}RESTHandler creates a new REST handler
func New{{pascalCase .Struct.Name}}RESTHandler(service *{{pascalCase .Struct.Name}}Service) *{{pascalCase .Struct.Name}}RESTHandler {
	return &{{pascalCase .Struct.Name}}RESTHandler{
		service: service,
	}
}

// ServeHTTP implements http.Handler interface
func (h *{{pascalCase .Struct.Name}}RESTHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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

func (h *{{pascalCase .Struct.Name}}RESTHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	// Implementation
}

func (h *{{pascalCase .Struct.Name}}RESTHandler) handlePost(w http.ResponseWriter, r *http.Request) {
	// Implementation
}

func (h *{{pascalCase .Struct.Name}}RESTHandler) handlePut(w http.ResponseWriter, r *http.Request) {
	// Implementation
}

func (h *{{pascalCase .Struct.Name}}RESTHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	// Implementation
}
`

// restRoutesTemplate generates REST route definitions
//
//nolint:unused // TODO: Implement REST route generation in future PR
const restRoutesTemplate = `package routes

import (
	"github.com/gorilla/mux"
)

// Register{{pascalCase .Struct.Name}}Routes registers REST routes for {{.Struct.Name}}
func Register{{pascalCase .Struct.Name}}Routes(router *mux.Router, handler *{{pascalCase .Struct.Name}}Handler) {
	// API v1 routes
	v1 := router.PathPrefix("/api/v1").Subrouter()

	// {{pascalCase .Struct.Name}} routes
	v1.HandleFunc("/{{kebabCase (pluralize .Struct.Name)}}", handler.List{{pascalCase (pluralize .Struct.Name)}}).Methods("GET")
	v1.HandleFunc("/{{kebabCase (pluralize .Struct.Name)}}", handler.Create{{pascalCase .Struct.Name}}).Methods("POST")
	v1.HandleFunc("/{{kebabCase (pluralize .Struct.Name)}}/{id}", handler.Get{{pascalCase .Struct.Name}}).Methods("GET")
	v1.HandleFunc("/{{kebabCase (pluralize .Struct.Name)}}/{id}", handler.Update{{pascalCase .Struct.Name}}).Methods("PUT")
	v1.HandleFunc("/{{kebabCase (pluralize .Struct.Name)}}/{id}", handler.Delete{{pascalCase .Struct.Name}}).Methods("DELETE")
}
`

// modelStructTemplate generates model structs
const modelStructTemplate = `package {{snakeCase .Struct.Name}}

// Note: The main {{pascalCase .Struct.Name}} struct is defined in {{snakeCase .Struct.Name}}.go
// This file contains only the DTO (Data Transfer Object) types for API requests and responses

// Create{{pascalCase .Struct.Name}}Request is the request payload for creating a {{.Struct.Name}}
type Create{{pascalCase .Struct.Name}}Request struct {
{{range .Struct.Fields}}{{if not (isStandardField .Name)}}
	{{pascalCase .Name}} {{goType .Type}} {{jsonTag .Name true}}
{{end}}{{end}}
}

// Update{{pascalCase .Struct.Name}}Request is the request payload for updating a {{.Struct.Name}}
type Update{{pascalCase .Struct.Name}}Request struct {
{{range .Struct.Fields}}{{if not (isStandardField .Name)}}
	{{pascalCase .Name}} {{goType .Type}} {{jsonTag .Name true}}
{{end}}{{end}}
}

// {{pascalCase .Struct.Name}}Response represents a {{.Struct.Name}} response
type {{pascalCase .Struct.Name}}Response struct {
	ID        int64  {{structTag (dict "json" "id")}}
	CreatedAt string {{structTag (dict "json" "created_at")}}
	UpdatedAt string {{structTag (dict "json" "updated_at")}}
{{range .Struct.Fields}}{{if not (isStandardField .Name)}}
	{{pascalCase .Name}} {{goType .Type}} {{structTag (dict "json" (snakeCase .Name))}}
{{end}}{{end}}
}
`

// modelRepoTemplate generates repository layer
const modelRepoTemplate = `package {{snakeCase .Struct.Name}}

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/labstack/echo/v4"
)

// {{camelCase .Struct.Name}}RepositoryImpl implements {{pascalCase .Struct.Name}}Repository interface
type {{camelCase .Struct.Name}}RepositoryImpl struct {
	db *sql.DB
}

// New{{pascalCase .Struct.Name}}Repository creates a new repository
func New{{pascalCase .Struct.Name}}Repository(db *sql.DB) {{pascalCase .Struct.Name}}Repository {
	return &{{camelCase .Struct.Name}}RepositoryImpl{
		db: db,
	}
}

// Create creates a new {{.Struct.Name}} and returns the ID
func (r *{{camelCase .Struct.Name}}RepositoryImpl) Create(c echo.Context, req *Create{{pascalCase .Struct.Name}}Request) (int64, error) {
	now := time.Now()
{{if eq (index .Config "db_dialect") "sqlite"}}
	query := ` + "`" + `
		INSERT INTO {{snakeCase (pluralize .Struct.Name)}} (created_at, updated_at{{range .Struct.Fields}}{{if not (isStandardField .Name)}}, {{snakeCase .Name}}{{end}}{{end}})
		VALUES (?, ?{{range .Struct.Fields}}{{if not (isStandardField .Name)}}, ?{{end}}{{end}})
	` + "`" + `

	result, err := r.db.ExecContext(c.Request().Context(), query, now.Format(time.RFC3339), now.Format(time.RFC3339){{range .Struct.Fields}}{{if not (isStandardField .Name)}}, req.{{pascalCase .Name}}{{end}}{{end}})
	if err != nil {
		return 0, fmt.Errorf("failed to create {{.Struct.Name}}: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return id, nil
{{else}}
	query := ` + "`" + `
		INSERT INTO {{snakeCase (pluralize .Struct.Name)}} (created_at, updated_at{{range .Struct.Fields}}{{if not (isStandardField .Name)}}, {{snakeCase .Name}}{{end}}{{end}})
		VALUES ($1, $2{{range $i, $f := .Struct.Fields}}{{if not (isStandardField .Name)}}, ${{add $i 3}}{{end}}{{end}})
		RETURNING id
	` + "`" + `

	var id int64
	err := r.db.QueryRowContext(c.Request().Context(), query, now, now{{range .Struct.Fields}}{{if not (isStandardField .Name)}}, req.{{pascalCase .Name}}{{end}}{{end}}).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to create {{.Struct.Name}}: %w", err)
	}

	return id, nil
{{end}}
}

// GetByID retrieves a {{.Struct.Name}} by ID
func (r *{{camelCase .Struct.Name}}RepositoryImpl) GetByID(c echo.Context, id int64) (*{{pascalCase .Struct.Name}}Response, error) {
{{if eq (index .Config "db_dialect") "sqlite"}}
	query := ` + "`" + `
		SELECT id, created_at, updated_at{{range .Struct.Fields}}{{if not (isStandardField .Name)}}, {{snakeCase .Name}}{{end}}{{end}}
		FROM {{snakeCase (pluralize .Struct.Name)}}
		WHERE id = ?
	` + "`" + `

	{{camelCase .Struct.Name}} := &{{pascalCase .Struct.Name}}Response{}
	err := r.db.QueryRowContext(c.Request().Context(), query, id).Scan(
		&{{camelCase .Struct.Name}}.ID,
		&{{camelCase .Struct.Name}}.CreatedAt,
		&{{camelCase .Struct.Name}}.UpdatedAt,
{{range .Struct.Fields}}{{if not (isStandardField .Name)}}		&{{camelCase $.Struct.Name}}.{{pascalCase .Name}},
{{end}}{{end}}	)
{{else}}
	query := ` + "`" + `
		SELECT id, created_at, updated_at{{range .Struct.Fields}}{{if not (isStandardField .Name)}}, {{snakeCase .Name}}{{end}}{{end}}
		FROM {{snakeCase (pluralize .Struct.Name)}}
		WHERE id = $1
	` + "`" + `

	{{camelCase .Struct.Name}} := &{{pascalCase .Struct.Name}}Response{}
	var createdAt, updatedAt time.Time
	err := r.db.QueryRowContext(c.Request().Context(), query, id).Scan(
		&{{camelCase .Struct.Name}}.ID,
		&createdAt,
		&updatedAt,
{{range .Struct.Fields}}{{if not (isStandardField .Name)}}		&{{camelCase $.Struct.Name}}.{{pascalCase .Name}},
{{end}}{{end}}	)

	if err == nil {
		{{camelCase .Struct.Name}}.CreatedAt = createdAt.Format(time.RFC3339)
		{{camelCase .Struct.Name}}.UpdatedAt = updatedAt.Format(time.RFC3339)
	}
{{end}}

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("{{.Struct.Name}} not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get {{.Struct.Name}}: %w", err)
	}

	return {{camelCase .Struct.Name}}, nil
}

// List retrieves all {{pluralize .Struct.Name}}
func (r *{{camelCase .Struct.Name}}RepositoryImpl) List(c echo.Context) ([]*{{pascalCase .Struct.Name}}Response, error) {
	query := ` + "`" + `
		SELECT id, created_at, updated_at{{range .Struct.Fields}}{{if not (isStandardField .Name)}}, {{snakeCase .Name}}{{end}}{{end}}
		FROM {{snakeCase (pluralize .Struct.Name)}}
		ORDER BY created_at DESC
	` + "`" + `

	rows, err := r.db.QueryContext(c.Request().Context(), query)
	if err != nil {
		return nil, fmt.Errorf("failed to list {{pluralize .Struct.Name}}: %w", err)
	}
	defer rows.Close()

	{{camelCase (pluralize .Struct.Name)}} := make([]*{{pascalCase .Struct.Name}}Response, 0)
	for rows.Next() {
		{{camelCase .Struct.Name}} := &{{pascalCase .Struct.Name}}Response{}
{{if eq (index .Config "db_dialect") "sqlite"}}
		if err := rows.Scan(
			&{{camelCase .Struct.Name}}.ID,
			&{{camelCase .Struct.Name}}.CreatedAt,
			&{{camelCase .Struct.Name}}.UpdatedAt,
{{range .Struct.Fields}}{{if not (isStandardField .Name)}}			&{{camelCase $.Struct.Name}}.{{pascalCase .Name}},
{{end}}{{end}}		); err != nil {
			return nil, fmt.Errorf("failed to scan {{.Struct.Name}}: %w", err)
		}
{{else}}
		var createdAt, updatedAt time.Time
		if err := rows.Scan(
			&{{camelCase .Struct.Name}}.ID,
			&createdAt,
			&updatedAt,
{{range .Struct.Fields}}{{if not (isStandardField .Name)}}			&{{camelCase $.Struct.Name}}.{{pascalCase .Name}},
{{end}}{{end}}		); err != nil {
			return nil, fmt.Errorf("failed to scan {{.Struct.Name}}: %w", err)
		}
		{{camelCase .Struct.Name}}.CreatedAt = createdAt.Format(time.RFC3339)
		{{camelCase .Struct.Name}}.UpdatedAt = updatedAt.Format(time.RFC3339)
{{end}}
		{{camelCase (pluralize .Struct.Name)}} = append({{camelCase (pluralize .Struct.Name)}}, {{camelCase .Struct.Name}})
	}

	return {{camelCase (pluralize .Struct.Name)}}, nil
}

// Update updates a {{.Struct.Name}}
func (r *{{camelCase .Struct.Name}}RepositoryImpl) Update(c echo.Context, id int64, req *Update{{pascalCase .Struct.Name}}Request) error {
	now := time.Now()
{{if eq (index .Config "db_dialect") "sqlite"}}
	query := ` + "`" + `
		UPDATE {{snakeCase (pluralize .Struct.Name)}}
		SET updated_at = ?{{range .Struct.Fields}}{{if not (isStandardField .Name)}}, {{snakeCase .Name}} = ?{{end}}{{end}}
		WHERE id = ?
	` + "`" + `

	_, err := r.db.ExecContext(c.Request().Context(), query, now.Format(time.RFC3339){{range .Struct.Fields}}{{if not (isStandardField .Name)}}, req.{{pascalCase .Name}}{{end}}{{end}}, id)
{{else}}
	query := ` + "`" + `
		UPDATE {{snakeCase (pluralize .Struct.Name)}}
		SET updated_at = $1{{range $i, $f := .Struct.Fields}}{{if not (isStandardField .Name)}}, {{snakeCase .Name}} = ${{add $i 2}}{{end}}{{end}}
		WHERE id = ${{add (len .Struct.Fields) 2}}
	` + "`" + `

	_, err := r.db.ExecContext(c.Request().Context(), query, now{{range .Struct.Fields}}{{if not (isStandardField .Name)}}, req.{{pascalCase .Name}}{{end}}{{end}}, id)
{{end}}
	if err != nil {
		return fmt.Errorf("failed to update {{.Struct.Name}}: %w", err)
	}

	return nil
}

// Delete deletes a {{.Struct.Name}}
func (r *{{camelCase .Struct.Name}}RepositoryImpl) Delete(c echo.Context, id int64) error {
{{if eq (index .Config "db_dialect") "sqlite"}}
	query := ` + "`" + `DELETE FROM {{snakeCase (pluralize .Struct.Name)}} WHERE id = ?` + "`" + `
{{else}}
	query := ` + "`" + `DELETE FROM {{snakeCase (pluralize .Struct.Name)}} WHERE id = $1` + "`" + `
{{end}}
	_, err := r.db.ExecContext(c.Request().Context(), query, id)
	if err != nil {
		return fmt.Errorf("failed to delete {{.Struct.Name}}: %w", err)
	}

	return nil
}
`

// migrationUpTemplate generates database migration
const migrationUpTemplate = `-- Migration: Create {{snakeCase (pluralize .Struct.Name)}} table
{{$dialect := index .Config "db_dialect"}}
CREATE TABLE IF NOT EXISTS {{snakeCase (pluralize .Struct.Name)}} (
    id {{sqlPrimaryKey $dialect}},
    created_at {{sqlTimestampType $dialect true}},
    updated_at {{sqlTimestampType $dialect true}}
{{range .Struct.Fields}}{{if and (ne .Name "ID") (ne .Name "Id") (ne .Name "CreatedAt") (ne .Name "Createdat") (ne .Name "UpdatedAt") (ne .Name "Updatedat")}},
    {{snakeCase .Name}} {{sqlTypeForDialect .Type $dialect}}{{end}}
{{end}}
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_{{snakeCase (pluralize .Struct.Name)}}_created_at ON {{snakeCase (pluralize .Struct.Name)}} (created_at);
CREATE INDEX IF NOT EXISTS idx_{{snakeCase (pluralize .Struct.Name)}}_updated_at ON {{snakeCase (pluralize .Struct.Name)}} (updated_at);
`

// testHandlerTemplate generates handler tests
const testHandlerTemplate = `package {{snakeCase .Struct.Name}}

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

// Mock{{pascalCase .Struct.Name}}Service is a mock implementation for testing
type Mock{{pascalCase .Struct.Name}}Service struct {
	CreateFunc  func(c echo.Context, req *Create{{pascalCase .Struct.Name}}Request) (*{{pascalCase .Struct.Name}}Response, error)
	GetByIDFunc func(c echo.Context, id int64) (*{{pascalCase .Struct.Name}}Response, error)
	ListFunc    func(c echo.Context) ([]*{{pascalCase .Struct.Name}}Response, error)
	UpdateFunc  func(c echo.Context, id int64, req *Update{{pascalCase .Struct.Name}}Request) (*{{pascalCase .Struct.Name}}Response, error)
	DeleteFunc  func(c echo.Context, id int64) error
}

func (m *Mock{{pascalCase .Struct.Name}}Service) Create(c echo.Context, req *Create{{pascalCase .Struct.Name}}Request) (*{{pascalCase .Struct.Name}}Response, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(c, req)
	}
	return &{{pascalCase .Struct.Name}}Response{ID: 1}, nil
}

func (m *Mock{{pascalCase .Struct.Name}}Service) GetByID(c echo.Context, id int64) (*{{pascalCase .Struct.Name}}Response, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(c, id)
	}
	return &{{pascalCase .Struct.Name}}Response{ID: id}, nil
}

func (m *Mock{{pascalCase .Struct.Name}}Service) List(c echo.Context) ([]*{{pascalCase .Struct.Name}}Response, error) {
	if m.ListFunc != nil {
		return m.ListFunc(c)
	}
	return []*{{pascalCase .Struct.Name}}Response{ {ID: 1} }, nil
}

func (m *Mock{{pascalCase .Struct.Name}}Service) Update(c echo.Context, id int64, req *Update{{pascalCase .Struct.Name}}Request) (*{{pascalCase .Struct.Name}}Response, error) {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(c, id, req)
	}
	return &{{pascalCase .Struct.Name}}Response{ID: id}, nil
}

func (m *Mock{{pascalCase .Struct.Name}}Service) Delete(c echo.Context, id int64) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(c, id)
	}
	return nil
}

func TestCreate{{pascalCase .Struct.Name}}(t *testing.T) {
	// Setup
	e := echo.New()
	mockService := &Mock{{pascalCase .Struct.Name}}Service{}
	handler := New{{pascalCase .Struct.Name}}Handler(mockService)

	reqBody := ` + "`" + `{"id":1}` + "`" + `
	req := httptest.NewRequest(http.MethodPost, "/{{kebabCase (pluralize .Struct.Name)}}", strings.NewReader(reqBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	// Execute
	err := handler.Create(c)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, rec.Code)
}

func TestGet{{pascalCase .Struct.Name}}(t *testing.T) {
	// Setup
	e := echo.New()
	mockService := &Mock{{pascalCase .Struct.Name}}Service{}
	handler := New{{pascalCase .Struct.Name}}Handler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/{{kebabCase (pluralize .Struct.Name)}}/1", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/{{kebabCase (pluralize .Struct.Name)}}/:id")
	c.SetParamNames("id")
	c.SetParamValues("1")

	// Execute
	err := handler.Get(c)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestList{{pascalCase .Struct.Name}}(t *testing.T) {
	// Setup
	e := echo.New()
	mockService := &Mock{{pascalCase .Struct.Name}}Service{}
	handler := New{{pascalCase .Struct.Name}}Handler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/{{kebabCase (pluralize .Struct.Name)}}", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	// Execute
	err := handler.List(c)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var result []*{{pascalCase .Struct.Name}}Response
	json.Unmarshal(rec.Body.Bytes(), &result)
	assert.NotEmpty(t, result)
}

func TestUpdate{{pascalCase .Struct.Name}}(t *testing.T) {
	// Setup
	e := echo.New()
	mockService := &Mock{{pascalCase .Struct.Name}}Service{}
	handler := New{{pascalCase .Struct.Name}}Handler(mockService)

	reqBody := ` + "`" + `{"id":1}` + "`" + `
	req := httptest.NewRequest(http.MethodPut, "/{{kebabCase (pluralize .Struct.Name)}}/1", strings.NewReader(reqBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/{{kebabCase (pluralize .Struct.Name)}}/:id")
	c.SetParamNames("id")
	c.SetParamValues("1")

	// Execute
	err := handler.Update(c)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestDelete{{pascalCase .Struct.Name}}(t *testing.T) {
	// Setup
	e := echo.New()
	mockService := &Mock{{pascalCase .Struct.Name}}Service{}
	handler := New{{pascalCase .Struct.Name}}Handler(mockService)

	req := httptest.NewRequest(http.MethodDelete, "/{{kebabCase (pluralize .Struct.Name)}}/1", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/{{kebabCase (pluralize .Struct.Name)}}/:id")
	c.SetParamNames("id")
	c.SetParamValues("1")

	// Execute
	err := handler.Delete(c)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, rec.Code)
}
`

// dtoTemplate generates Data Transfer Objects
// In flat domain structure, DTOs are defined in the model file to avoid duplication
const dtoTemplate = `package {{snakeCase .Struct.Name}}

// DTO types are defined in the model file ({{snakeCase .Struct.Name}}_model.go)
// to avoid duplication in flat package structure
`

// validatorTemplate generates validation logic
const validatorTemplate = `package {{snakeCase .Struct.Name}}

import (
	"fmt"
)

// {{pascalCase .Struct.Name}}Validator validates {{.Struct.Name}} data
type {{pascalCase .Struct.Name}}Validator struct{}

// New{{pascalCase .Struct.Name}}Validator creates a new validator
func New{{pascalCase .Struct.Name}}Validator() *{{pascalCase .Struct.Name}}Validator {
	return &{{pascalCase .Struct.Name}}Validator{}
}

// Validate validates {{.Struct.Name}} fields
func (v *{{pascalCase .Struct.Name}}Validator) Validate(data interface{}) error {
	// TODO: Implement validation logic
	return nil
}
`

// RegisterBuiltinTemplates registers all built-in templates with a registry
func RegisterBuiltinTemplates(registry *Registry) error {
	// Map template names to categories for organization
	categories := map[string]string{
		"handler":    "crud",
		"service":    "crud",
		"repository": "model",
		"model":      "model",
		"migration":  "migration",
		"dto":        "rest",
		"validator":  "rest",
		"test":       "test",
	}

	for name, content := range BuiltinTemplates {
		category := categories[name]
		if category != "" {
			if err := registry.RegisterWithCategory(name, content, category); err != nil {
				return errors.WrapInternal(err, "failed to register builtin template").
					WithContext("template_name", name).
					WithContext("category", category).
					WithModule("template").
					WithOperation("RegisterBuiltinTemplates")
			}
		} else {
			if err := registry.Register(name, content); err != nil {
				return errors.WrapInternal(err, "failed to register builtin template").
					WithContext("template_name", name).
					WithModule("template").
					WithOperation("RegisterBuiltinTemplates")
			}
		}
	}

	return nil
}
