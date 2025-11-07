//go:build integration

package integration

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
)

// RegisterTestModules registers modules for testing
func RegisterTestModules(t *testing.T, runtime *core.Runtime, modules ...core.Module) {
	t.Helper()

	for _, module := range modules {
		if err := runtime.Register(module); err != nil {
			t.Fatalf("failed to register module %s: %v", module.Name(), err)
		}
	}
}

// ExecutePipeline runs the complete pipeline
func ExecutePipeline(t *testing.T, env *IntegrationTestEnvironment) error {
	t.Helper()

	// Init, Run, and Shutdown phases
	if err := env.Runtime.Init(); err != nil {
		return fmt.Errorf("pipeline init failed: %w", err)
	}

	if err := env.Runtime.Run(); err != nil {
		return fmt.Errorf("pipeline run failed: %w", err)
	}

	if err := env.Runtime.Shutdown(); err != nil {
		return fmt.Errorf("pipeline shutdown failed: %w", err)
	}

	return nil
}

// AssertContextContains verifies context contains expected key
func AssertContextContains(t *testing.T, ctx *core.Context, key string) {
	t.Helper()

	_, ok := ctx.Get(key)
	if !ok {
		t.Errorf("expected context to contain key %q", key)
	}
}

// AssertContextValue verifies context value matches expected
func AssertContextValue(t *testing.T, ctx *core.Context, key string, expected interface{}) {
	t.Helper()

	value, ok := ctx.Get(key)
	if !ok {
		t.Errorf("expected context to contain key %q", key)
		return
	}

	if value != expected {
		t.Errorf("context[%q] = %v, want %v", key, value, expected)
	}
}

// AssertFileExists verifies file exists
func AssertFileExists(t *testing.T, env *IntegrationTestEnvironment, filename string) {
	t.Helper()

	if !env.FileExists(filename) {
		t.Errorf("expected file %q to exist", filename)
	}
}

// AssertFileContains verifies file contains expected content
func AssertFileContains(t *testing.T, env *IntegrationTestEnvironment, filename, expected string) {
	t.Helper()

	content, err := env.ReadOutputFile(filename)
	if err != nil {
		t.Errorf("failed to read file %q: %v", filename, err)
		return
	}

	if !strings.Contains(content, expected) {
		t.Errorf("file %q does not contain %q", filename, expected)
	}
}

// AssertNoError verifies no error occurred
func AssertNoError(t *testing.T, err error, msg string) {
	t.Helper()

	if err != nil {
		t.Errorf("%s: %v", msg, err)
	}
}

// AssertError verifies error occurred
func AssertError(t *testing.T, err error, msg string) {
	t.Helper()

	if err == nil {
		t.Errorf("%s: expected error but got nil", msg)
	}
}

// AssertErrorContains verifies error message contains expected text
func AssertErrorContains(t *testing.T, err error, expected string) {
	t.Helper()

	if err == nil {
		t.Errorf("expected error containing %q but got nil", expected)
		return
	}

	if !strings.Contains(err.Error(), expected) {
		t.Errorf("error %q does not contain %q", err.Error(), expected)
	}
}

// TestModule is a mock module for lifecycle testing
type TestModule struct {
	name           string
	dependencies   []string
	priority       int
	initCalled     bool
	processCalled  bool
	shutdownCalled bool
	initError      error
	processError   error
	shutdownError  error
	mu             sync.Mutex
}

// NewTestModule creates a test module
func NewTestModule(name string, deps []string, priority int) *TestModule {
	return &TestModule{
		name:         name,
		dependencies: deps,
		priority:     priority,
	}
}

func (m *TestModule) Name() string {
	return m.name
}

func (m *TestModule) DependsOn() []string {
	return m.dependencies
}

func (m *TestModule) Priority() int {
	return m.priority
}

func (m *TestModule) Init(ctx *core.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.initCalled = true
	ctx.Logger.Debug("test module init", "module", m.name)

	if m.initError != nil {
		return m.initError
	}

	ctx.Set(fmt.Sprintf("%s.init", m.name), true)
	return nil
}

func (m *TestModule) Process(ctx *core.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.processCalled = true
	ctx.Logger.Debug("test module process", "module", m.name)

	if m.processError != nil {
		return m.processError
	}

	ctx.Set(fmt.Sprintf("%s.processed", m.name), true)
	ctx.EventBus.Publish(fmt.Sprintf("%s.complete", m.name), m.name, m.name)
	return nil
}

func (m *TestModule) Shutdown(ctx *core.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.shutdownCalled = true
	ctx.Logger.Debug("test module shutdown", "module", m.name)

	if m.shutdownError != nil {
		return m.shutdownError
	}

	return nil
}

// WasCalled returns lifecycle call status
func (m *TestModule) WasCalled() (init, process, shutdown bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.initCalled, m.processCalled, m.shutdownCalled
}

// SetInitError configures init to return error
func (m *TestModule) SetInitError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.initError = err
}

// SetProcessError configures process to return error
func (m *TestModule) SetProcessError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.processError = err
}

// SetShutdownError configures shutdown to return error
func (m *TestModule) SetShutdownError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.shutdownError = err
}

// GenerateBlogModel returns a Blog model fixture
func GenerateBlogModel() string {
	return `package models

// Blog represents a blog post
// @meta:table blogs
// @meta:api /api/blogs
type Blog struct {
	ID        int64     ` + "`" + `json:"id" db:"id"` + "`" + `
	Title     string    ` + "`" + `json:"title" db:"title"` + "`" + `
	Content   string    ` + "`" + `json:"content" db:"content"` + "`" + `
	AuthorID  int64     ` + "`" + `json:"author_id" db:"author_id"` + "`" + `
	CreatedAt time.Time ` + "`" + `json:"created_at" db:"created_at"` + "`" + `
	UpdatedAt time.Time ` + "`" + `json:"updated_at" db:"updated_at"` + "`" + `
}
`
}

// GenerateCommentModel returns a Comment model fixture
func GenerateCommentModel() string {
	return `package models

// Comment represents a blog comment
// @meta:table comments
// @meta:api /api/comments
type Comment struct {
	ID        int64     ` + "`" + `json:"id" db:"id"` + "`" + `
	BlogID    int64     ` + "`" + `json:"blog_id" db:"blog_id"` + "`" + `
	UserID    int64     ` + "`" + `json:"user_id" db:"user_id"` + "`" + `
	Content   string    ` + "`" + `json:"content" db:"content"` + "`" + `
	CreatedAt time.Time ` + "`" + `json:"created_at" db:"created_at"` + "`" + `
}
`
}

// GenerateUserModel returns a User model fixture
func GenerateUserModel() string {
	return `package models

// User represents an application user
// @meta:table users
// @meta:api /api/users
type User struct {
	ID        int64     ` + "`" + `json:"id" db:"id"` + "`" + `
	Email     string    ` + "`" + `json:"email" db:"email"` + "`" + `
	Name      string    ` + "`" + `json:"name" db:"name"` + "`" + `
	CreatedAt time.Time ` + "`" + `json:"created_at" db:"created_at"` + "`" + `
}
`
}

// WaitForEvent waits for event with timeout
func WaitForEvent(t *testing.T, ctx *core.Context, eventName string, timeout time.Duration) bool {
	t.Helper()

	received := make(chan bool, 1)

	ctx.EventBus.Subscribe(eventName, func(event core.Event) {
		received <- true
	})

	select {
	case <-received:
		return true
	case <-time.After(timeout):
		return false
	}
}
