package migration

import (
	"fmt"
	"strings"
	"time"

	"github.com/kousha/gometa/core"
)

// SQLGenerator generates SQL migration files from struct definitions
type SQLGenerator struct {
	dialect SQLDialect
}

// SQLDialect represents a SQL database dialect
type SQLDialect string

const (
	// DialectPostgreSQL represents PostgreSQL dialect
	DialectPostgreSQL SQLDialect = "postgresql"
	// DialectMySQL represents MySQL dialect
	DialectMySQL SQLDialect = "mysql"
	// DialectSQLite represents SQLite dialect
	DialectSQLite SQLDialect = "sqlite"
)

// NewSQLGenerator creates a new SQL generator
func NewSQLGenerator(dialect SQLDialect) *SQLGenerator {
	return &SQLGenerator{
		dialect: dialect,
	}
}

// TableDefinition represents a database table definition
type TableDefinition struct {
	Name        string
	Columns     []ColumnDefinition
	Indexes     []IndexDefinition
	Constraints []string
}

// ColumnDefinition represents a table column
type ColumnDefinition struct {
	Name       string
	Type       string
	Nullable   bool
	PrimaryKey bool
	Unique     bool
	Default    string
}

// IndexDefinition represents a table index
type IndexDefinition struct {
	Name    string
	Columns []string
	Unique  bool
}

// GenerateCreateTable generates CREATE TABLE SQL
func (g *SQLGenerator) GenerateCreateTable(table *TableDefinition) string {
	var sql strings.Builder

	sql.WriteString(fmt.Sprintf("CREATE TABLE %s (\n", g.quoteIdentifier(table.Name)))

	// Add columns
	for i, col := range table.Columns {
		sql.WriteString("  ")
		sql.WriteString(g.generateColumnDefinition(&col))
		if i < len(table.Columns)-1 || len(table.Constraints) > 0 {
			sql.WriteString(",")
		}
		sql.WriteString("\n")
	}

	// Add constraints
	for i, constraint := range table.Constraints {
		sql.WriteString("  ")
		sql.WriteString(constraint)
		if i < len(table.Constraints)-1 {
			sql.WriteString(",")
		}
		sql.WriteString("\n")
	}

	sql.WriteString(");")

	return sql.String()
}

// GenerateDropTable generates DROP TABLE SQL
func (g *SQLGenerator) GenerateDropTable(tableName string) string {
	return fmt.Sprintf("DROP TABLE IF EXISTS %s;", g.quoteIdentifier(tableName))
}

// GenerateAddColumn generates ALTER TABLE ADD COLUMN SQL
func (g *SQLGenerator) GenerateAddColumn(tableName string, column *ColumnDefinition) string {
	return fmt.Sprintf(
		"ALTER TABLE %s ADD COLUMN %s;",
		g.quoteIdentifier(tableName),
		g.generateColumnDefinition(column),
	)
}

// GenerateDropColumn generates ALTER TABLE DROP COLUMN SQL
func (g *SQLGenerator) GenerateDropColumn(tableName, columnName string) string {
	return fmt.Sprintf(
		"ALTER TABLE %s DROP COLUMN %s;",
		g.quoteIdentifier(tableName),
		g.quoteIdentifier(columnName),
	)
}

// GenerateCreateIndex generates CREATE INDEX SQL
func (g *SQLGenerator) GenerateCreateIndex(tableName string, index *IndexDefinition) string {
	indexType := "INDEX"
	if index.Unique {
		indexType = "UNIQUE INDEX"
	}

	columns := make([]string, len(index.Columns))
	for i, col := range index.Columns {
		columns[i] = g.quoteIdentifier(col)
	}

	return fmt.Sprintf(
		"CREATE %s %s ON %s (%s);",
		indexType,
		g.quoteIdentifier(index.Name),
		g.quoteIdentifier(tableName),
		strings.Join(columns, ", "),
	)
}

// GenerateDropIndex generates DROP INDEX SQL
func (g *SQLGenerator) GenerateDropIndex(indexName string) string {
	return fmt.Sprintf("DROP INDEX IF EXISTS %s;", g.quoteIdentifier(indexName))
}

// generateColumnDefinition generates a column definition
func (g *SQLGenerator) generateColumnDefinition(col *ColumnDefinition) string {
	var parts []string

	parts = append(parts, g.quoteIdentifier(col.Name))
	parts = append(parts, col.Type)

	if col.PrimaryKey {
		parts = append(parts, "PRIMARY KEY")
	}

	if !col.Nullable && !col.PrimaryKey {
		parts = append(parts, "NOT NULL")
	}

	if col.Unique && !col.PrimaryKey {
		parts = append(parts, "UNIQUE")
	}

	if col.Default != "" {
		parts = append(parts, fmt.Sprintf("DEFAULT %s", col.Default))
	}

	return strings.Join(parts, " ")
}

// quoteIdentifier quotes an identifier based on dialect
func (g *SQLGenerator) quoteIdentifier(identifier string) string {
	switch g.dialect {
	case DialectPostgreSQL:
		return fmt.Sprintf(`"%s"`, identifier)
	case DialectMySQL:
		return fmt.Sprintf("`%s`", identifier)
	case DialectSQLite:
		return fmt.Sprintf(`"%s"`, identifier)
	default:
		return identifier
	}
}

// GenerateMigrationFromStruct generates migration from a struct metadata
func (g *SQLGenerator) GenerateMigrationFromStruct(structName string, fields map[string]string) *Migration {
	tableName := g.toSnakeCase(structName)

	// Build table definition
	table := &TableDefinition{
		Name:    tableName,
		Columns: []ColumnDefinition{},
		Indexes: []IndexDefinition{},
	}

	// Add id column
	table.Columns = append(table.Columns, ColumnDefinition{
		Name:       "id",
		Type:       g.getAutoIncrementType(),
		PrimaryKey: true,
		Nullable:   false,
	})

	// Add fields
	for fieldName, fieldType := range fields {
		table.Columns = append(table.Columns, ColumnDefinition{
			Name:     g.toSnakeCase(fieldName),
			Type:     g.mapGoTypeToSQL(fieldType),
			Nullable: true,
		})
	}

	// Add timestamps
	table.Columns = append(table.Columns,
		ColumnDefinition{
			Name:     "created_at",
			Type:     g.getTimestampType(),
			Nullable: false,
			Default:  g.getCurrentTimestamp(),
		},
		ColumnDefinition{
			Name:     "updated_at",
			Type:     g.getTimestampType(),
			Nullable: false,
			Default:  g.getCurrentTimestamp(),
		},
	)

	// Generate migration
	version := time.Now().Format("20060102150405")
	createSQL := g.GenerateCreateTable(table)
	dropSQL := g.GenerateDropTable(tableName)

	migration := &Migration{
		Version:     version,
		Name:        fmt.Sprintf("create_%s_table", tableName),
		Description: fmt.Sprintf("Create %s table", tableName),
		Up: func(ctx *core.Context) error {
			ctx.Logger.Info("Executing SQL", "sql", createSQL)
			ctx.Set(fmt.Sprintf("migration.%s.up.sql", version), createSQL)
			return nil
		},
		Down: func(ctx *core.Context) error {
			ctx.Logger.Info("Executing SQL", "sql", dropSQL)
			ctx.Set(fmt.Sprintf("migration.%s.down.sql", version), dropSQL)
			return nil
		},
		Timestamp: time.Now(),
	}

	return migration
}

// mapGoTypeToSQL maps Go types to SQL types
func (g *SQLGenerator) mapGoTypeToSQL(goType string) string {
	switch goType {
	case "string":
		return g.getVarcharType(255)
	case "int", "int32":
		return "INTEGER"
	case "int64":
		return "BIGINT"
	case "float64":
		return "DOUBLE PRECISION"
	case "bool":
		return "BOOLEAN"
	case "time.Time":
		return g.getTimestampType()
	default:
		return "TEXT"
	}
}

// getAutoIncrementType returns the auto-increment type for the dialect
func (g *SQLGenerator) getAutoIncrementType() string {
	switch g.dialect {
	case DialectPostgreSQL:
		return "SERIAL"
	case DialectMySQL:
		return "INT AUTO_INCREMENT"
	case DialectSQLite:
		return "INTEGER AUTOINCREMENT"
	default:
		return "INTEGER"
	}
}

// getTimestampType returns the timestamp type for the dialect
func (g *SQLGenerator) getTimestampType() string {
	switch g.dialect {
	case DialectPostgreSQL:
		return "TIMESTAMP WITH TIME ZONE"
	case DialectMySQL:
		return "TIMESTAMP"
	case DialectSQLite:
		return "DATETIME"
	default:
		return "TIMESTAMP"
	}
}

// getVarcharType returns the varchar type for the dialect
func (g *SQLGenerator) getVarcharType(length int) string {
	return fmt.Sprintf("VARCHAR(%d)", length)
}

// getCurrentTimestamp returns the current timestamp expression for the dialect
func (g *SQLGenerator) getCurrentTimestamp() string {
	switch g.dialect {
	case DialectPostgreSQL:
		return "CURRENT_TIMESTAMP"
	case DialectMySQL:
		return "CURRENT_TIMESTAMP"
	case DialectSQLite:
		return "CURRENT_TIMESTAMP"
	default:
		return "CURRENT_TIMESTAMP"
	}
}

// toSnakeCase converts CamelCase to snake_case
func (g *SQLGenerator) toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}
