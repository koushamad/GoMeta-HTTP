package migration

import (
	"fmt"
	"sort"
	"time"

	"github.com/kousha/gometa/core"
)

// Migration represents a database migration with up and down operations
type Migration struct {
	Version     string
	Name        string
	Description string
	Up          func(*core.Context) error
	Down        func(*core.Context) error
	Timestamp   time.Time
}

// MigrationModule manages database migrations
type MigrationModule struct {
	registry *MigrationRegistry
}

// NewMigrationModule creates a new migration module
func NewMigrationModule() *MigrationModule {
	return &MigrationModule{
		registry: NewMigrationRegistry(),
	}
}

// Name returns the module name
func (m *MigrationModule) Name() string {
	return "migration"
}

// DependsOn returns the names of modules this module depends on
func (m *MigrationModule) DependsOn() []string {
	return []string{"parser"}
}

// Priority returns the execution priority for this module
func (m *MigrationModule) Priority() int {
	return core.PriorityNormal
}

// Init initializes the migration module
func (m *MigrationModule) Init(ctx *core.Context) error {
	ctx.Logger.Info("Migration module initialized", "module", "migration")
	return nil
}

// Process processes migrations
func (m *MigrationModule) Process(ctx *core.Context) error {
	ctx.Logger.Info("Processing migrations", "module", "migration")

	// Publish before.migrate event
	ctx.EventBus.Publish("before.migrate", m.Name(), map[string]interface{}{
		"migration_count": m.registry.Count(),
	})

	// Get migrations from registry
	migrations := m.registry.GetAll()
	ctx.Logger.Info("Retrieved migrations from registry", "count", len(migrations))

	// Sort migrations by version
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	// Store migrations in context
	ctx.Set("migration.all", migrations)
	ctx.Set("migration.count", len(migrations))

	// Create migration plan
	plan := &MigrationPlan{
		Migrations: migrations,
		Direction:  DirectionUp,
		CreatedAt:  time.Now(),
	}

	ctx.Set("migration.plan", plan)

	// Publish after.migrate event
	ctx.EventBus.Publish("after.migrate", m.Name(), map[string]interface{}{
		"migration_count": len(migrations),
		"plan":            plan,
	})

	ctx.Logger.Info("Migration processing complete", "count", len(migrations))
	return nil
}

// Shutdown cleans up the migration module
func (m *MigrationModule) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("Migration module shutdown", "module", "migration")
	return nil
}

// Register registers a migration with the module
func (m *MigrationModule) Register(migration *Migration) error {
	return m.registry.Register(migration)
}

// GetRegistry returns the migration registry
func (m *MigrationModule) GetRegistry() *MigrationRegistry {
	return m.registry
}

// MigrationDirection represents the direction of migration execution
type MigrationDirection string

const (
	DirectionUp   MigrationDirection = "up"
	DirectionDown MigrationDirection = "down"
)

// MigrationPlan represents a plan for executing migrations
type MigrationPlan struct {
	Migrations []*Migration
	Direction  MigrationDirection
	CreatedAt  time.Time
}

// Execute executes the migration plan
func (p *MigrationPlan) Execute(ctx *core.Context) error {
	for _, migration := range p.Migrations {
		if p.Direction == DirectionUp {
			ctx.Logger.Info("Executing migration UP", "version", migration.Version, "name", migration.Name)
			if err := migration.Up(ctx); err != nil {
				return fmt.Errorf("migration %s up failed: %w", migration.Version, err)
			}
		} else {
			ctx.Logger.Info("Executing migration DOWN", "version", migration.Version, "name", migration.Name)
			if err := migration.Down(ctx); err != nil {
				return fmt.Errorf("migration %s down failed: %w", migration.Version, err)
			}
		}
	}
	return nil
}

// Validate validates the migration plan
func (p *MigrationPlan) Validate() error {
	if len(p.Migrations) == 0 {
		return fmt.Errorf("migration plan is empty")
	}

	// Check for duplicate versions
	versions := make(map[string]bool)
	for _, migration := range p.Migrations {
		if versions[migration.Version] {
			return fmt.Errorf("duplicate migration version: %s", migration.Version)
		}
		versions[migration.Version] = true

		// Validate migration has both up and down
		if migration.Up == nil {
			return fmt.Errorf("migration %s missing Up function", migration.Version)
		}
		if migration.Down == nil {
			return fmt.Errorf("migration %s missing Down function", migration.Version)
		}
	}

	return nil
}
