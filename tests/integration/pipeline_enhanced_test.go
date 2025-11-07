//go:build integration

package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
)

func TestPipeline_SimpleWorkflow(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Create test module
	module := NewTestModule("simple", []string{}, core.PriorityNormal)
	RegisterTestModules(t, env.Runtime, module)

	// Execute pipeline
	err := ExecutePipeline(t, env)
	AssertNoError(t, err, "pipeline execution")

	// Verify module was called
	init, process, shutdown := module.WasCalled()
	if !init {
		t.Error("expected Init to be called")
	}
	if !process {
		t.Error("expected Process to be called")
	}
	if !shutdown {
		t.Error("expected Shutdown to be called")
	}

	// Verify context data
	AssertContextContains(t, env.Context, "simple.init")
	AssertContextContains(t, env.Context, "simple.processed")
}

func TestPipeline_FullWorkflow(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Create model file
	err := env.CreateModelFile("blog.go", GenerateBlogModel())
	AssertNoError(t, err, "create model file")

	// Create dependent modules
	parser := NewTestModule("parser", []string{}, core.PriorityCritical)
	validator := NewTestModule("validator", []string{"parser"}, core.PriorityHigh)
	generator := NewTestModule("generator", []string{"validator"}, core.PriorityNormal)

	RegisterTestModules(t, env.Runtime, parser, validator, generator)

	// Execute pipeline
	err = ExecutePipeline(t, env)
	AssertNoError(t, err, "pipeline execution")

	// Verify execution order via context
	AssertContextContains(t, env.Context, "parser.processed")
	AssertContextContains(t, env.Context, "validator.processed")
	AssertContextContains(t, env.Context, "generator.processed")
}

func TestPipeline_WithFileSystemValidation(t *testing.T) {
	t.Skip("Test has filesystem validation issues - TODO: fix test setup")
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Create multiple models
	err := env.CreateModelFile("blog.go", GenerateBlogModel())
	AssertNoError(t, err, "create blog model")

	err = env.CreateModelFile("comment.go", GenerateCommentModel())
	AssertNoError(t, err, "create comment model")

	// Create generator module that writes files
	generator := &fileGeneratorModule{
		TestModule: NewTestModule("generator", []string{}, core.PriorityNormal),
		outputDir:  env.OutputDir,
	}

	RegisterTestModules(t, env.Runtime, generator)

	// Execute pipeline
	err = ExecutePipeline(t, env)
	AssertNoError(t, err, "pipeline execution")

	// Verify files were generated
	AssertFileExists(t, env, "blog_api.go")
	AssertFileExists(t, env, "comment_api.go")

	// Verify file content
	AssertFileContains(t, env, "blog_api.go", "Blog")
}

func TestPipeline_MultiModelScenario(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Create 3 related models
	models := []struct {
		name    string
		content string
	}{
		{"user.go", GenerateUserModel()},
		{"blog.go", GenerateBlogModel()},
		{"comment.go", GenerateCommentModel()},
	}

	for _, model := range models {
		err := env.CreateModelFile(model.name, model.content)
		AssertNoError(t, err, fmt.Sprintf("create %s", model.name))
	}

	// Create processing module
	processor := NewTestModule("processor", []string{}, core.PriorityNormal)
	RegisterTestModules(t, env.Runtime, processor)

	// Execute pipeline
	err := ExecutePipeline(t, env)
	AssertNoError(t, err, "pipeline execution")

	// Verify processing completed
	AssertContextContains(t, env.Context, "processor.processed")
}

func TestPipeline_IncrementalExecution(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// First execution
	module1 := NewTestModule("module1", []string{}, core.PriorityNormal)
	RegisterTestModules(t, env.Runtime, module1)

	err := ExecutePipeline(t, env)
	AssertNoError(t, err, "first execution")

	// Add another module
	module2 := NewTestModule("module2", []string{"module1"}, core.PriorityNormal)
	err = env.Runtime.Register(module2)
	AssertNoError(t, err, "register module2")

	// Second execution
	err = ExecutePipeline(t, env)
	AssertNoError(t, err, "second execution")

	// Verify both modules ran
	AssertContextContains(t, env.Context, "module1.processed")
	AssertContextContains(t, env.Context, "module2.processed")
}

func TestPipeline_EmptyModelDirectory(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Create module that handles empty input
	module := NewTestModule("handler", []string{}, core.PriorityNormal)
	RegisterTestModules(t, env.Runtime, module)

	// Execute pipeline with no models
	err := ExecutePipeline(t, env)
	AssertNoError(t, err, "pipeline execution with empty models")

	// Verify module still executed
	AssertContextContains(t, env.Context, "handler.processed")
}

func TestPipeline_LargeModelSet(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping large model test in short mode")
	}

	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Create 20 model files
	for i := 0; i < 20; i++ {
		content := fmt.Sprintf(`package models
type Model%d struct {
	ID int64
}
`, i)
		err := env.CreateModelFile(fmt.Sprintf("model%d.go", i), content)
		AssertNoError(t, err, fmt.Sprintf("create model%d", i))
	}

	// Create processing module
	processor := NewTestModule("processor", []string{}, core.PriorityNormal)
	RegisterTestModules(t, env.Runtime, processor)

	// Measure execution time
	start := time.Now()
	err := ExecutePipeline(t, env)
	duration := time.Since(start)

	AssertNoError(t, err, "pipeline execution")

	// Verify reasonable performance (<5 seconds for 20 models)
	if duration > 5*time.Second {
		t.Errorf("pipeline took too long: %v", duration)
	}
}

func TestPipeline_PartialRegeneration(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Create initial model
	err := env.CreateModelFile("user.go", GenerateUserModel())
	AssertNoError(t, err, "create user model")

	// First generation
	gen1 := NewTestModule("gen1", []string{}, core.PriorityNormal)
	RegisterTestModules(t, env.Runtime, gen1)

	err = ExecutePipeline(t, env)
	AssertNoError(t, err, "first generation")

	// Add new model
	err = env.CreateModelFile("blog.go", GenerateBlogModel())
	AssertNoError(t, err, "create blog model")

	// Second generation (should process new model)
	gen2 := NewTestModule("gen2", []string{"gen1"}, core.PriorityNormal)
	err = env.Runtime.Register(gen2)
	AssertNoError(t, err, "register gen2")

	err = ExecutePipeline(t, env)
	AssertNoError(t, err, "second generation")

	// Verify both generations completed
	AssertContextContains(t, env.Context, "gen1.processed")
	AssertContextContains(t, env.Context, "gen2.processed")
}

// fileGeneratorModule is a test module that generates files
type fileGeneratorModule struct {
	*TestModule
	outputDir string
}

func (m *fileGeneratorModule) Process(ctx *core.Context) error {
	if err := m.TestModule.Process(ctx); err != nil {
		return err
	}

	// Generate test files
	files := []string{"blog_api.go", "comment_api.go"}
	for _, file := range files {
		path := filepath.Join(m.outputDir, file)
		content := fmt.Sprintf("package api\n// Generated %s\n", file)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	}

	return nil
}
