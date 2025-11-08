package migration

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
)

func TestNewSQLGenerator(t *testing.T) {
	generator := NewSQLGenerator(DialectPostgreSQL)

	if generator == nil {
		t.Fatal("Expected non-nil generator")
	}

	if generator.dialect != DialectPostgreSQL {
		t.Errorf("Expected dialect PostgreSQL, got %s", generator.dialect)
	}
}

func TestGenerateCreateTable(t *testing.T) {
	tests := []struct {
		name     string
		dialect  SQLDialect
		table    *TableDefinition
		expected []string // strings that should be in the output
	}{
		{
			name:    "PostgreSQL simple table",
			dialect: DialectPostgreSQL,
			table: &TableDefinition{
				Name: "users",
				Columns: []ColumnDefinition{
					{Name: "id", Type: "SERIAL", PrimaryKey: true, Nullable: false},
					{Name: "name", Type: "VARCHAR(255)", Nullable: false},
					{Name: "email", Type: "VARCHAR(255)", Nullable: false, Unique: true},
				},
			},
			expected: []string{
				"CREATE TABLE",
				`"users"`,
				`"id" SERIAL PRIMARY KEY`,
				`"name" VARCHAR(255) NOT NULL`,
				`"email" VARCHAR(255) NOT NULL UNIQUE`,
			},
		},
		{
			name:    "MySQL simple table",
			dialect: DialectMySQL,
			table: &TableDefinition{
				Name: "posts",
				Columns: []ColumnDefinition{
					{Name: "id", Type: "INT AUTO_INCREMENT", PrimaryKey: true},
					{Name: "title", Type: "VARCHAR(255)", Nullable: false},
				},
			},
			expected: []string{
				"CREATE TABLE",
				"`posts`",
				"`id` INT AUTO_INCREMENT PRIMARY KEY",
				"`title` VARCHAR(255) NOT NULL",
			},
		},
		{
			name:    "SQLite with default",
			dialect: DialectSQLite,
			table: &TableDefinition{
				Name: "settings",
				Columns: []ColumnDefinition{
					{Name: "id", Type: "INTEGER AUTOINCREMENT", PrimaryKey: true},
					{Name: "active", Type: "BOOLEAN", Nullable: false, Default: "1"},
				},
			},
			expected: []string{
				"CREATE TABLE",
				`"settings"`,
				`"id" INTEGER AUTOINCREMENT PRIMARY KEY`,
				`"active" BOOLEAN NOT NULL DEFAULT 1`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator := NewSQLGenerator(tt.dialect)
			sql := generator.GenerateCreateTable(tt.table)

			for _, expected := range tt.expected {
				if !strings.Contains(sql, expected) {
					t.Errorf("Expected SQL to contain '%s', got:\n%s", expected, sql)
				}
			}
		})
	}
}

func TestGenerateDropTable(t *testing.T) {
	tests := []struct {
		name      string
		dialect   SQLDialect
		tableName string
		expected  string
	}{
		{
			name:      "PostgreSQL",
			dialect:   DialectPostgreSQL,
			tableName: "users",
			expected:  `DROP TABLE IF EXISTS "users";`,
		},
		{
			name:      "MySQL",
			dialect:   DialectMySQL,
			tableName: "posts",
			expected:  "DROP TABLE IF EXISTS `posts`;",
		},
		{
			name:      "SQLite",
			dialect:   DialectSQLite,
			tableName: "settings",
			expected:  `DROP TABLE IF EXISTS "settings";`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator := NewSQLGenerator(tt.dialect)
			sql := generator.GenerateDropTable(tt.tableName)

			if sql != tt.expected {
				t.Errorf("Expected SQL:\n%s\nGot:\n%s", tt.expected, sql)
			}
		})
	}
}

func TestGenerateAddColumn(t *testing.T) {
	generator := NewSQLGenerator(DialectPostgreSQL)

	column := &ColumnDefinition{
		Name:     "age",
		Type:     "INTEGER",
		Nullable: true,
	}

	sql := generator.GenerateAddColumn("users", column)

	expected := []string{
		"ALTER TABLE",
		`"users"`,
		"ADD COLUMN",
		`"age" INTEGER`,
	}

	for _, exp := range expected {
		if !strings.Contains(sql, exp) {
			t.Errorf("Expected SQL to contain '%s', got: %s", exp, sql)
		}
	}
}

func TestGenerateDropColumn(t *testing.T) {
	generator := NewSQLGenerator(DialectPostgreSQL)
	sql := generator.GenerateDropColumn("users", "age")

	expected := []string{
		"ALTER TABLE",
		`"users"`,
		"DROP COLUMN",
		`"age"`,
	}

	for _, exp := range expected {
		if !strings.Contains(sql, exp) {
			t.Errorf("Expected SQL to contain '%s', got: %s", exp, sql)
		}
	}
}

func TestGenerateCreateIndex(t *testing.T) {
	tests := []struct {
		name      string
		dialect   SQLDialect
		tableName string
		index     *IndexDefinition
		expected  []string
	}{
		{
			name:      "Simple index",
			dialect:   DialectPostgreSQL,
			tableName: "users",
			index: &IndexDefinition{
				Name:    "idx_users_email",
				Columns: []string{"email"},
				Unique:  false,
			},
			expected: []string{
				"CREATE INDEX",
				`"idx_users_email"`,
				`"users"`,
				`"email"`,
			},
		},
		{
			name:      "Unique index",
			dialect:   DialectPostgreSQL,
			tableName: "users",
			index: &IndexDefinition{
				Name:    "idx_users_username",
				Columns: []string{"username"},
				Unique:  true,
			},
			expected: []string{
				"CREATE UNIQUE INDEX",
				`"idx_users_username"`,
				`"users"`,
				`"username"`,
			},
		},
		{
			name:      "Composite index",
			dialect:   DialectPostgreSQL,
			tableName: "posts",
			index: &IndexDefinition{
				Name:    "idx_posts_user_date",
				Columns: []string{"user_id", "created_at"},
				Unique:  false,
			},
			expected: []string{
				"CREATE INDEX",
				`"idx_posts_user_date"`,
				`"posts"`,
				`"user_id"`,
				`"created_at"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator := NewSQLGenerator(tt.dialect)
			sql := generator.GenerateCreateIndex(tt.tableName, tt.index)

			for _, exp := range tt.expected {
				if !strings.Contains(sql, exp) {
					t.Errorf("Expected SQL to contain '%s', got: %s", exp, sql)
				}
			}
		})
	}
}

func TestGenerateDropIndex(t *testing.T) {
	generator := NewSQLGenerator(DialectPostgreSQL)
	sql := generator.GenerateDropIndex("idx_users_email")

	expected := []string{
		"DROP INDEX IF EXISTS",
		`"idx_users_email"`,
	}

	for _, exp := range expected {
		if !strings.Contains(sql, exp) {
			t.Errorf("Expected SQL to contain '%s', got: %s", exp, sql)
		}
	}
}

func TestMapGoTypeToSQL(t *testing.T) {
	generator := NewSQLGenerator(DialectPostgreSQL)

	tests := []struct {
		goType   string
		expected string
	}{
		{"string", "VARCHAR(255)"},
		{"int", "INTEGER"},
		{"int32", "INTEGER"},
		{"int64", "BIGINT"},
		{"float64", "DOUBLE PRECISION"},
		{"bool", "BOOLEAN"},
		{"time.Time", "TIMESTAMP WITH TIME ZONE"},
		{"unknown", "TEXT"},
	}

	for _, tt := range tests {
		t.Run(tt.goType, func(t *testing.T) {
			result := generator.mapGoTypeToSQL(tt.goType)
			if result != tt.expected {
				t.Errorf("Expected %s for %s, got %s", tt.expected, tt.goType, result)
			}
		})
	}
}

func TestGetAutoIncrementType(t *testing.T) {
	tests := []struct {
		dialect  SQLDialect
		expected string
	}{
		{DialectPostgreSQL, "SERIAL"},
		{DialectMySQL, "INT AUTO_INCREMENT"},
		{DialectSQLite, "INTEGER AUTOINCREMENT"},
	}

	for _, tt := range tests {
		t.Run(string(tt.dialect), func(t *testing.T) {
			generator := NewSQLGenerator(tt.dialect)
			result := generator.getAutoIncrementType()
			if result != tt.expected {
				t.Errorf("Expected %s for %s, got %s", tt.expected, tt.dialect, result)
			}
		})
	}
}

func TestGetTimestampType(t *testing.T) {
	tests := []struct {
		dialect  SQLDialect
		expected string
	}{
		{DialectPostgreSQL, "TIMESTAMP WITH TIME ZONE"},
		{DialectMySQL, "TIMESTAMP"},
		{DialectSQLite, "DATETIME"},
	}

	for _, tt := range tests {
		t.Run(string(tt.dialect), func(t *testing.T) {
			generator := NewSQLGenerator(tt.dialect)
			result := generator.getTimestampType()
			if result != tt.expected {
				t.Errorf("Expected %s for %s, got %s", tt.expected, tt.dialect, result)
			}
		})
	}
}

func TestToSnakeCase(t *testing.T) {
	generator := NewSQLGenerator(DialectPostgreSQL)

	tests := []struct {
		input    string
		expected string
	}{
		{"User", "user"},
		{"UserProfile", "user_profile"},
		{"HTTPResponse", "h_t_t_p_response"},
		{"createdAt", "created_at"},
		{"ID", "i_d"},
		{"simple", "simple"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := generator.toSnakeCase(tt.input)
			if result != tt.expected {
				t.Errorf("Expected %s for %s, got %s", tt.expected, tt.input, result)
			}
		})
	}
}

func TestQuoteIdentifier(t *testing.T) {
	tests := []struct {
		dialect    SQLDialect
		identifier string
		expected   string
	}{
		{DialectPostgreSQL, "users", `"users"`},
		{DialectMySQL, "users", "`users`"},
		{DialectSQLite, "users", `"users"`},
	}

	for _, tt := range tests {
		t.Run(string(tt.dialect), func(t *testing.T) {
			generator := NewSQLGenerator(tt.dialect)
			result := generator.quoteIdentifier(tt.identifier)
			if result != tt.expected {
				t.Errorf("Expected %s for %s in %s, got %s",
					tt.expected, tt.identifier, tt.dialect, result)
			}
		})
	}
}

func TestGenerateMigrationFromStruct(t *testing.T) {
	generator := NewSQLGenerator(DialectPostgreSQL)

	fields := map[string]string{
		"Name":  "string",
		"Email": "string",
		"Age":   "int",
	}

	migration := generator.GenerateMigrationFromStruct("User", fields)

	if migration == nil {
		t.Fatal("Expected non-nil migration")
	}

	if migration.Version == "" {
		t.Error("Expected non-empty version")
	}

	if migration.Name != "create_user_table" {
		t.Errorf("Expected name 'create_user_table', got %s", migration.Name)
	}

	if migration.Description != "Create user table" {
		t.Errorf("Expected description 'Create user table', got %s", migration.Description)
	}

	if migration.Up == nil {
		t.Error("Expected non-nil Up function")
	}

	if migration.Down == nil {
		t.Error("Expected non-nil Down function")
	}

	// Test execution
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Execute Up
	if err := migration.Up(ctx); err != nil {
		t.Fatalf("Up migration failed: %v", err)
	}

	// Check if SQL was stored in context
	upSQLKey := fmt.Sprintf("migration.%s.up.sql", migration.Version)
	upSQL, ok := ctx.Get(upSQLKey)
	if !ok {
		t.Fatal("Expected up SQL in context")
	}

	upSQLStr := upSQL.(string)

	// Verify up SQL contains expected elements
	expectedInUp := []string{
		"CREATE TABLE",
		`"user"`,
		`"id"`,
		`"name"`,
		`"email"`,
		`"age"`,
		`"created_at"`,
		`"updated_at"`,
	}

	for _, exp := range expectedInUp {
		if !strings.Contains(upSQLStr, exp) {
			t.Errorf("Expected up SQL to contain '%s', got:\n%s", exp, upSQLStr)
		}
	}

	// Execute Down
	if err := migration.Down(ctx); err != nil {
		t.Fatalf("Down migration failed: %v", err)
	}

	// Check if SQL was stored in context
	downSQLKey := fmt.Sprintf("migration.%s.down.sql", migration.Version)
	downSQL, ok := ctx.Get(downSQLKey)
	if !ok {
		t.Fatal("Expected down SQL in context")
	}

	downSQLStr := downSQL.(string)

	// Verify down SQL contains expected elements
	expectedInDown := []string{
		"DROP TABLE IF EXISTS",
		`"user"`,
	}

	for _, exp := range expectedInDown {
		if !strings.Contains(downSQLStr, exp) {
			t.Errorf("Expected down SQL to contain '%s', got:\n%s", exp, downSQLStr)
		}
	}
}

func TestGenerateMigrationFromStructVariousTypes(t *testing.T) {
	generator := NewSQLGenerator(DialectPostgreSQL)

	fields := map[string]string{
		"Title":       "string",
		"Views":       "int64",
		"Rating":      "float64",
		"Published":   "bool",
		"PublishedAt": "time.Time",
		"Content":     "unknown_type", // Should map to TEXT
	}

	migration := generator.GenerateMigrationFromStruct("Post", fields)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	if err := migration.Up(ctx); err != nil {
		t.Fatalf("Up migration failed: %v", err)
	}

	upSQLKey := fmt.Sprintf("migration.%s.up.sql", migration.Version)
	upSQL, _ := ctx.Get(upSQLKey)
	upSQLStr := upSQL.(string)

	// Verify type mappings
	typeChecks := []string{
		"VARCHAR(255)",             // string
		"BIGINT",                   // int64
		"DOUBLE PRECISION",         // float64
		"BOOLEAN",                  // bool
		"TIMESTAMP WITH TIME ZONE", // time.Time
		"TEXT",                     // unknown_type
	}

	for _, typeCheck := range typeChecks {
		if !strings.Contains(upSQLStr, typeCheck) {
			t.Errorf("Expected up SQL to contain type '%s', got:\n%s", typeCheck, upSQLStr)
		}
	}
}

func TestDialectSpecificSQL(t *testing.T) {
	dialects := []SQLDialect{
		DialectPostgreSQL,
		DialectMySQL,
		DialectSQLite,
	}

	for _, dialect := range dialects {
		t.Run(string(dialect), func(t *testing.T) {
			generator := NewSQLGenerator(dialect)

			fields := map[string]string{
				"Name": "string",
			}

			migration := generator.GenerateMigrationFromStruct("Test", fields)

			cfg := config.DefaultConfig()
			logger := core.NewLogger(cfg.Logging)
			ctx := core.NewContext(cfg, logger)

			if err := migration.Up(ctx); err != nil {
				t.Fatalf("Up migration failed for %s: %v", dialect, err)
			}

			upSQLKey := fmt.Sprintf("migration.%s.up.sql", migration.Version)
			upSQL, ok := ctx.Get(upSQLKey)
			if !ok {
				t.Fatalf("Expected up SQL in context for %s", dialect)
			}

			upSQLStr := upSQL.(string)

			// Verify dialect-specific elements
			if dialect == DialectPostgreSQL {
				if !strings.Contains(upSQLStr, "SERIAL") {
					t.Error("Expected PostgreSQL SERIAL type")
				}
			}

			if dialect == DialectMySQL {
				if !strings.Contains(upSQLStr, "AUTO_INCREMENT") {
					t.Error("Expected MySQL AUTO_INCREMENT")
				}
			}

			if dialect == DialectSQLite {
				if !strings.Contains(upSQLStr, "AUTOINCREMENT") {
					t.Error("Expected SQLite AUTOINCREMENT")
				}
			}
		})
	}
}
