package migration

import (
	"fmt"
	"sort"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/observability"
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
	*core.BaseModule
	registry *MigrationRegistry
	metrics  *observability.MetricsCollector
}

// NewMigrationModule creates a new migration module
func NewMigrationModule() *MigrationModule {
	return &MigrationModule{
		BaseModule: core.NewBaseModule("migration").
			WithDependencies("parser").
			WithPriority(core.PriorityNormal),
		registry: NewMigrationRegistry(),
	}
}

// Init initializes the migration module
func (m *MigrationModule) Init(ctx *core.Context) error {
	startTime := time.Now()
	defer func() {
		if m.metrics != nil {
			m.metrics.RecordHistogram("module.init.duration_ms", float64(time.Since(startTime).Milliseconds()))
			m.metrics.SetLabels("module.init.duration_ms", map[string]string{"module": m.Name()})
		}
	}()

	// Get metrics collector from context
	if metricsRaw, ok := ctx.Get("metrics.collector"); ok {
		if metrics, ok := metricsRaw.(*observability.MetricsCollector); ok {
			m.metrics = metrics
		}
	}

	ctx.Logger.Info("Migration module initialized", "module", "migration")
	return nil
}

// Process processes migrations
func (m *MigrationModule) Process(ctx *core.Context) error {
	startTime := time.Now()
	var processingErr error

	defer func() {
		duration := time.Since(startTime)
		if m.metrics != nil {
			m.metrics.RecordHistogram("module.process.duration_ms", float64(duration.Milliseconds()))
			m.metrics.SetLabels("module.process.duration_ms", map[string]string{"module": m.Name()})
			m.metrics.IncrementCounter("module.executions.total", 1)
			m.metrics.SetLabels("module.executions.total", map[string]string{"module": m.Name()})

			if processingErr != nil {
				m.metrics.IncrementCounter("module.failure.total", 1)
				m.metrics.SetLabels("module.failure.total", map[string]string{"module": m.Name()})
			} else {
				m.metrics.IncrementCounter("module.success.total", 1)
				m.metrics.SetLabels("module.success.total", map[string]string{"module": m.Name()})
			}
		}
	}()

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

	// Record migration-specific metrics
	if m.metrics != nil {
		m.metrics.IncrementCounter("migration.count.total", int64(len(migrations)))
		m.metrics.SetGauge("migration.registered.count", float64(m.registry.Count()))
	}

	ctx.Logger.Info("Migration processing complete", "count", len(migrations))
	return nil
}

// Shutdown cleans up the migration module
func (m *MigrationModule) Shutdown(ctx *core.Context) error {
	startTime := time.Now()
	defer func() {
		if m.metrics != nil {
			m.metrics.RecordHistogram("module.shutdown.duration_ms", float64(time.Since(startTime).Milliseconds()))
			m.metrics.SetLabels("module.shutdown.duration_ms", map[string]string{"module": m.Name()})
		}
	}()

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
