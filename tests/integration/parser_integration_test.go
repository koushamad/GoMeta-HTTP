//go:build integration
// +build integration

package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/parser"
)

// TestParserComplexStructs tests parsing of complex struct definitions
func TestParserComplexStructs(t *testing.T) {
	tmpDir := t.TempDir()

	// Create complex model with various field types, tags, and relationships
	modelFile := filepath.Join(tmpDir, "models", "complex.go")
	os.MkdirAll(filepath.Dir(modelFile), 0755)

	modelContent := `package models

import "time"

// User represents a complex user model with various field types
// @gometa:model
// @gometa:table users
type User struct {
	// Primary key with auto-increment
	ID uint ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `

	// String fields with various validations
	Email    string ` + "`" + `json:"email" gometa:"unique;required;email"` + "`" + `
	Username string ` + "`" + `json:"username" gometa:"unique;required;min:3;max:50"` + "`" + `
	Name     string ` + "`" + `json:"name" gometa:"required;max:100"` + "`" + `
	Bio      string ` + "`" + `json:"bio" gometa:"max:500"` + "`" + `

	// Numeric fields
	Age    int     ` + "`" + `json:"age" gometa:"min:0;max:150"` + "`" + `
	Score  float64 ` + "`" + `json:"score" gometa:"min:0;max:100"` + "`" + `
	Points uint    ` + "`" + `json:"points" gometa:"default:0"` + "`" + `

	// Boolean fields
	IsActive  bool ` + "`" + `json:"is_active" gometa:"default:true"` + "`" + `
	IsDeleted bool ` + "`" + `json:"is_deleted" gometa:"default:false"` + "`" + `

	// Time fields
	CreatedAt time.Time  ` + "`" + `json:"created_at" gometa:"auto_now_add"` + "`" + `
	UpdatedAt time.Time  ` + "`" + `json:"updated_at" gometa:"auto_now"` + "`" + `
	DeletedAt *time.Time ` + "`" + `json:"deleted_at,omitempty" gometa:"nullable"` + "`" + `

	// Pointer fields
	MiddleName *string ` + "`" + `json:"middle_name,omitempty" gometa:"nullable;max:50"` + "`" + `
	Nickname   *string ` + "`" + `json:"nickname,omitempty" gometa:"nullable;max:30"` + "`" + `

	// Slice fields
	Tags      []string ` + "`" + `json:"tags" gometa:"nullable"` + "`" + `
	Roles     []string ` + "`" + `json:"roles" gometa:"required"` + "`" + `

	// Relationship fields
	ProfileID uint    ` + "`" + `json:"profile_id" gometa:"foreign_key:Profile"` + "`" + `
	Profile   Profile ` + "`" + `json:"profile" gometa:"belongs_to:Profile"` + "`" + `

	// Many-to-many relationship
	GroupIDs []uint  ` + "`" + `json:"group_ids" gometa:"many_to_many:Group"` + "`" + `
	Groups   []Group ` + "`" + `json:"groups" gometa:"many_to_many:Group"` + "`" + `
}

// Profile represents a user profile
// @gometa:model
// @gometa:table profiles
type Profile struct {
	ID        uint   ` + "`" + `json:"id" gometa:"primary_key"` + "`" + `
	Avatar    string ` + "`" + `json:"avatar" gometa:"url"` + "`" + `
	Website   string ` + "`" + `json:"website" gometa:"url;nullable"` + "`" + `
	Location  string ` + "`" + `json:"location" gometa:"max:100"` + "`" + `
	CreatedAt time.Time ` + "`" + `json:"created_at"` + "`" + `
}

// Group represents a user group
// @gometa:model
// @gometa:table groups
type Group struct {
	ID          uint   ` + "`" + `json:"id" gometa:"primary_key"` + "`" + `
	Name        string ` + "`" + `json:"name" gometa:"required;unique"` + "`" + `
	Description string ` + "`" + `json:"description" gometa:"max:500"` + "`" + `
	CreatedAt   time.Time ` + "`" + `json:"created_at"` + "`" + `
}

// Post represents a blog post with embedded metadata
// @gometa:model
// @gometa:table posts
type Post struct {
	ID        uint   ` + "`" + `json:"id" gometa:"primary_key"` + "`" + `
	Title     string ` + "`" + `json:"title" gometa:"required;max:200"` + "`" + `
	Content   string ` + "`" + `json:"content" gometa:"required"` + "`" + `
	Slug      string ` + "`" + `json:"slug" gometa:"unique;required"` + "`" + `
	Status    string ` + "`" + `json:"status" gometa:"enum:draft,published,archived"` + "`" + `

	// Author relationship
	AuthorID  uint ` + "`" + `json:"author_id" gometa:"foreign_key:User"` + "`" + `
	Author    User ` + "`" + `json:"author" gometa:"belongs_to:User"` + "`" + `

	// Embedded metadata
	Metadata PostMetadata ` + "`" + `json:"metadata" gometa:"embedded"` + "`" + `

	// Many-to-many with tags
	Tags []Tag ` + "`" + `json:"tags" gometa:"many_to_many:Tag"` + "`" + `

	ViewCount    int       ` + "`" + `json:"view_count" gometa:"default:0"` + "`" + `
	PublishedAt  *time.Time ` + "`" + `json:"published_at,omitempty" gometa:"nullable"` + "`" + `
	CreatedAt    time.Time ` + "`" + `json:"created_at"` + "`" + `
	UpdatedAt    time.Time ` + "`" + `json:"updated_at"` + "`" + `
}

// PostMetadata is embedded in Post
type PostMetadata struct {
	Keywords    []string ` + "`" + `json:"keywords"` + "`" + `
	Description string   ` + "`" + `json:"description" gometa:"max:300"` + "`" + `
	FeaturedImage string ` + "`" + `json:"featured_image" gometa:"url"` + "`" + `
}

// Tag represents a post tag
// @gometa:model
// @gometa:table tags
type Tag struct {
	ID   uint   ` + "`" + `json:"id" gometa:"primary_key"` + "`" + `
	Name string ` + "`" + `json:"name" gometa:"required;unique"` + "`" + `
	Slug string ` + "`" + `json:"slug" gometa:"required;unique"` + "`" + `
}
`
	os.WriteFile(modelFile, []byte(modelContent), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test\ngo 1.22\n"), 0644)

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Paths.Models = filepath.Join(tmpDir, "models")
	cfg.Paths.Generated = filepath.Join(tmpDir, "generated")
	cfg.Logging.Level = "error"

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	parserMod := parser.NewParser()
	if err := parserMod.Init(ctx); err != nil {
		t.Fatalf("Parser init failed: %v", err)
	}

	if err := parserMod.Process(ctx); err != nil {
		t.Fatalf("Parser process failed: %v", err)
	}

	// Verify all structs were parsed
	enriched, ok := ctx.Get("parser.enriched_structs")
	if !ok {
		t.Fatal("parser.enriched_structs not found")
	}

	enrichedStructs, ok := enriched.([]*parser.EnrichedStruct)
	if !ok {
		t.Fatalf("enriched_structs has wrong type: %T", enriched)
	}

	// Should have parsed: User, Profile, Group, Post, PostMetadata, Tag (6 structs)
	// Note: PostMetadata is parsed even without @gometa:model because it's embedded in Post
	if len(enrichedStructs) != 6 {
		t.Fatalf("Expected 6 structs, got %d", len(enrichedStructs))
	}

	// Verify User struct has all fields
	var userStruct *parser.EnrichedStruct
	for _, s := range enrichedStructs {
		if s.Name == "User" {
			userStruct = s
			break
		}
	}
	if userStruct == nil {
		t.Fatal("User struct not found")
	}

	// User should have ~20+ fields
	if len(userStruct.EnrichedFields) < 20 {
		t.Errorf("Expected User to have 20+ fields, got %d", len(userStruct.EnrichedFields))
	}

	// Verify relationships were detected
	relationships, ok := ctx.Get("parser.relationships")
	if !ok {
		t.Fatal("parser.relationships not found")
	}
	if relationships == nil {
		t.Fatal("relationships is nil")
	}

	// Verify metadata was created
	metadata, ok := ctx.Get("parser.struct_metadata")
	if !ok {
		t.Fatal("parser.struct_metadata not found")
	}
	if metadata == nil {
		t.Fatal("metadata is nil")
	}

	parserMod.Shutdown(ctx)
	t.Logf("Successfully parsed %d complex structs with relationships", len(enrichedStructs))
}

// TestParserEdgeCases tests parser with edge cases and error conditions
func TestParserEdgeCases(t *testing.T) {
	tests := []struct {
		name          string
		modelContent  string
		expectError   bool
		errorContains string
	}{
		{
			name: "struct_without_gometa_tag",
			modelContent: `package models
type Regular struct {
	ID uint
	Name string
}`,
			expectError: false, // Should parse but not include in enriched structs
		},
		{
			name: "struct_with_invalid_tag",
			modelContent: `package models
// @gometa:model
// @gometa:invalid_directive
type Invalid struct {
	ID uint ` + "`" + `json:"id"` + "`" + `
}`,
			expectError: false, // Parser should handle unknown directives gracefully
		},
		{
			name: "struct_with_circular_reference",
			modelContent: `package models
// @gometa:model
type Node struct {
	ID uint ` + "`" + `json:"id"` + "`" + `
	ParentID uint ` + "`" + `json:"parent_id" gometa:"foreign_key:Node"` + "`" + `
	Parent *Node ` + "`" + `json:"parent" gometa:"belongs_to:Node"` + "`" + `
	Children []Node ` + "`" + `json:"children" gometa:"has_many:Node"` + "`" + `
}`,
			expectError: false, // Should handle self-referential relationships
		},
		{
			name: "empty_struct",
			modelContent: `package models
// @gometa:model
type Empty struct {}`,
			expectError: false, // Should parse empty struct
		},
		{
			name: "struct_with_embedded_fields",
			modelContent: `package models
import "time"

type BaseModel struct {
	ID uint ` + "`" + `json:"id"` + "`" + `
	CreatedAt time.Time ` + "`" + `json:"created_at"` + "`" + `
}

// @gometa:model
type Item struct {
	BaseModel
	Name string ` + "`" + `json:"name"` + "`" + `
}`,
			expectError: false, // Should handle embedded structs
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			modelFile := filepath.Join(tmpDir, "models", "test.go")
			os.MkdirAll(filepath.Dir(modelFile), 0755)
			os.WriteFile(modelFile, []byte(tt.modelContent), 0644)
			os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test\ngo 1.22\n"), 0644)

			cfg := config.DefaultConfig()
			cfg.Project.Root = tmpDir
			cfg.Paths.Models = filepath.Join(tmpDir, "models")
			cfg.Paths.Generated = filepath.Join(tmpDir, "generated")
			cfg.Logging.Level = "error"

			logger := core.NewLogger(cfg.Logging)
			ctx := core.NewContext(cfg, logger)

			parserMod := parser.NewParser()
			parserMod.Init(ctx)
			err := parserMod.Process(ctx)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error containing '%s', got nil", tt.errorContains)
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}

			parserMod.Shutdown(ctx)
		})
	}
}

// TestParserPackageDiscovery tests package discovery and recursive scanning
func TestParserPackageDiscovery(t *testing.T) {
	tmpDir := t.TempDir()

	// Create nested package structure
	dirs := []string{
		filepath.Join(tmpDir, "models"),
		filepath.Join(tmpDir, "models", "user"),
		filepath.Join(tmpDir, "models", "post"),
		filepath.Join(tmpDir, "models", "admin"),
	}

	for _, dir := range dirs {
		os.MkdirAll(dir, 0755)
	}

	// Create models in different packages
	files := map[string]string{
		filepath.Join(tmpDir, "models", "base.go"): `package models
// @gometa:model
type Base struct {
	ID uint ` + "`" + `json:"id"` + "`" + `
}`,
		filepath.Join(tmpDir, "models", "user", "user.go"): `package user
// @gometa:model
type User struct {
	ID uint ` + "`" + `json:"id"` + "`" + `
	Name string ` + "`" + `json:"name"` + "`" + `
}`,
		filepath.Join(tmpDir, "models", "post", "post.go"): `package post
// @gometa:model
type Post struct {
	ID uint ` + "`" + `json:"id"` + "`" + `
	Title string ` + "`" + `json:"title"` + "`" + `
}`,
		filepath.Join(tmpDir, "models", "admin", "admin.go"): `package admin
// @gometa:model
type Admin struct {
	ID uint ` + "`" + `json:"id"` + "`" + `
	Level int ` + "`" + `json:"level"` + "`" + `
}`,
	}

	for path, content := range files {
		os.WriteFile(path, []byte(content), 0644)
	}

	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test\ngo 1.22\n"), 0644)

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Paths.Models = filepath.Join(tmpDir, "models")
	cfg.Paths.Generated = filepath.Join(tmpDir, "generated")
	cfg.Logging.Level = "error"

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	parserMod := parser.NewParser()
	parserMod.Init(ctx)

	if err := parserMod.Process(ctx); err != nil {
		t.Fatalf("Parser process failed: %v", err)
	}

	enriched, ok := ctx.Get("parser.enriched_structs")
	if !ok {
		t.Fatal("parser.enriched_structs not found")
	}

	enrichedStructs, ok := enriched.([]*parser.EnrichedStruct)
	if !ok {
		t.Fatalf("enriched_structs has wrong type: %T", enriched)
	}

	// Parser scans all subdirectories recursively
	// So we get all 4 structs: Base, User, Post, Admin
	if len(enrichedStructs) != 4 {
		t.Errorf("Expected 4 structs from models directory tree, got %d", len(enrichedStructs))
	}

	// Verify structs were found (order may vary)
	foundNames := make(map[string]bool)
	for _, s := range enrichedStructs {
		foundNames[s.Name] = true
	}
	expected := []string{"Base", "User", "Post", "Admin"}
	for _, name := range expected {
		if !foundNames[name] {
			t.Errorf("Expected to find struct %s", name)
		}
	}

	parserMod.Shutdown(ctx)
	t.Logf("Successfully discovered and parsed %d models across packages", len(enrichedStructs))
}

// TestParserTypeResolution tests type resolver with various Go types
func TestParserTypeResolution(t *testing.T) {
	tmpDir := t.TempDir()
	modelFile := filepath.Join(tmpDir, "models", "types.go")
	os.MkdirAll(filepath.Dir(modelFile), 0755)

	modelContent := `package models

import (
	"time"
	"database/sql"
)

// @gometa:model
type TypeTest struct {
	// Basic types
	Int     int     ` + "`" + `json:"int"` + "`" + `
	Int8    int8    ` + "`" + `json:"int8"` + "`" + `
	Int16   int16   ` + "`" + `json:"int16"` + "`" + `
	Int32   int32   ` + "`" + `json:"int32"` + "`" + `
	Int64   int64   ` + "`" + `json:"int64"` + "`" + `
	Uint    uint    ` + "`" + `json:"uint"` + "`" + `
	Uint8   uint8   ` + "`" + `json:"uint8"` + "`" + `
	Uint16  uint16  ` + "`" + `json:"uint16"` + "`" + `
	Uint32  uint32  ` + "`" + `json:"uint32"` + "`" + `
	Uint64  uint64  ` + "`" + `json:"uint64"` + "`" + `
	Float32 float32 ` + "`" + `json:"float32"` + "`" + `
	Float64 float64 ` + "`" + `json:"float64"` + "`" + `
	Bool    bool    ` + "`" + `json:"bool"` + "`" + `
	String  string  ` + "`" + `json:"string"` + "`" + `
	Byte    byte    ` + "`" + `json:"byte"` + "`" + `
	Rune    rune    ` + "`" + `json:"rune"` + "`" + `

	// Pointer types
	IntPtr    *int     ` + "`" + `json:"int_ptr"` + "`" + `
	StringPtr *string  ` + "`" + `json:"string_ptr"` + "`" + `
	BoolPtr   *bool    ` + "`" + `json:"bool_ptr"` + "`" + `

	// Slice types
	IntSlice    []int    ` + "`" + `json:"int_slice"` + "`" + `
	StringSlice []string ` + "`" + `json:"string_slice"` + "`" + `
	ByteSlice   []byte   ` + "`" + `json:"byte_slice"` + "`" + `

	// Map types
	StringMap map[string]string ` + "`" + `json:"string_map"` + "`" + `
	IntMap    map[string]int    ` + "`" + `json:"int_map"` + "`" + `

	// Standard library types
	Time       time.Time     ` + "`" + `json:"time"` + "`" + `
	TimePtr    *time.Time    ` + "`" + `json:"time_ptr"` + "`" + `
	NullString sql.NullString ` + "`" + `json:"null_string"` + "`" + `
	NullInt64  sql.NullInt64  ` + "`" + `json:"null_int64"` + "`" + `
	NullBool   sql.NullBool   ` + "`" + `json:"null_bool"` + "`" + `

	// Array types
	IntArray    [5]int    ` + "`" + `json:"int_array"` + "`" + `
	StringArray [10]string ` + "`" + `json:"string_array"` + "`" + `
}
`
	os.WriteFile(modelFile, []byte(modelContent), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test\ngo 1.22\n"), 0644)

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Paths.Models = filepath.Join(tmpDir, "models")
	cfg.Paths.Generated = filepath.Join(tmpDir, "generated")
	cfg.Logging.Level = "error"

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	parserMod := parser.NewParser()
	parserMod.Init(ctx)

	if err := parserMod.Process(ctx); err != nil {
		t.Fatalf("Parser process failed: %v", err)
	}

	enriched, ok := ctx.Get("parser.enriched_structs")
	if !ok {
		t.Fatal("parser.enriched_structs not found")
	}

	enrichedStructs, ok := enriched.([]*parser.EnrichedStruct)
	if !ok {
		t.Fatalf("enriched_structs has wrong type: %T", enriched)
	}

	if len(enrichedStructs) != 1 {
		t.Fatalf("Expected 1 struct, got %d", len(enrichedStructs))
	}

	typeTest := enrichedStructs[0]
	if typeTest.Name != "TypeTest" {
		t.Fatalf("Expected TypeTest, got %s", typeTest.Name)
	}

	// Should have resolved all field types
	if len(typeTest.EnrichedFields) < 30 {
		t.Errorf("Expected 30+ fields with type info, got %d", len(typeTest.EnrichedFields))
	}

	// Verify type info was populated for fields
	for _, field := range typeTest.EnrichedFields {
		if field.TypeInfo == nil {
			t.Errorf("Field %s has nil TypeInfo", field.Name)
		}
	}

	parserMod.Shutdown(ctx)
	t.Logf("Successfully resolved types for %d fields", len(typeTest.EnrichedFields))
}
