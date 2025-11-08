package core

import (
	"sync"
	"testing"
	"time"
)

// TestTransactionWithRealContext tests transactions with all context fields
func TestTransactionWithRealContext(t *testing.T) {
	pluginsPath := "/tmp/test/plugins"
	config := &Config{
		Version: "1.0",
		Project: ProjectConfig{
			Name:   "test-app",
			Module: "github.com/test/app",
			Root:   "/tmp/test",
		},
		Paths: PathsConfig{
			Models:    "/tmp/test/models",
			Generated: "/tmp/test/generated",
			Templates: "/tmp/test/templates",
			Plugins:   &pluginsPath,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
		},
	}
	logger := NewLogger(config.Logging)
	ctx := NewContext(config, logger)

	// Verify context config is accessible
	if ctx.Config.Project.Root != "/tmp/test" {
		t.Error("Context config not properly set")
	}

	// Transaction should work with real context
	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	err = tx.Set("project_root", ctx.Config.Project.Root)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	err = tx.Commit()
	if err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	val, ok := ctx.Get("project_root")
	if !ok || val != "/tmp/test" {
		t.Errorf("Config value not persisted: got %v, ok %v", val, ok)
	}
}

// TestTransactionModulePattern simulates real module usage
func TestTransactionModulePattern(t *testing.T) {
	ctx := newTestContext()

	// Simulate a parsing module
	parseModule := func(tx *Transaction) error {
		models := []string{"User", "Post", "Comment"}
		if err := tx.Set("models", models); err != nil {
			return err
		}
		metadata := map[string]interface{}{
			"count": len(models),
			"time":  time.Now(),
		}
		return tx.Set("metadata", metadata)
	}

	// Simulate a validation module that reads from parsed output
	validateModule := func(tx *Transaction) error {
		models, ok := tx.Get("models")
		if !ok {
			t.Error("Models not found in transaction")
			return nil
		}

		modelsList := models.([]string)
		if len(modelsList) != 3 {
			t.Errorf("Expected 3 models, got %d", len(modelsList))
		}

		return tx.Set("validation_passed", true)
	}

	// Execute modules in transaction
	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}
	defer tx.Rollback()

	if err := parseModule(tx); err != nil {
		t.Fatalf("Parse module failed: %v", err)
	}

	if err := validateModule(tx); err != nil {
		t.Fatalf("Validate module failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// Verify all module outputs in context
	if models, ok := ctx.Get("models"); ok {
		if len(models.([]string)) != 3 {
			t.Error("Models not properly persisted")
		}
	}

	if passed, ok := ctx.Get("validation_passed"); !ok || !passed.(bool) {
		t.Error("Validation result not properly persisted")
	}
}

// TestTransactionPipeline simulates a multi-stage pipeline
func TestTransactionPipeline(t *testing.T) {
	ctx := newTestContext()

	// Stage 1: Input
	stageInput := func() error {
		tx, err := ctx.BeginTransaction()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		err = tx.Set("raw_input", "user_models.go")
		if err != nil {
			return err
		}

		return tx.Commit()
	}

	// Stage 2: Parse
	stageParse := func() error {
		tx, err := ctx.BeginTransaction()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		input, ok := tx.Get("raw_input")
		if !ok {
			t.Error("Raw input not found")
			return nil
		}

		if input != "user_models.go" {
			t.Errorf("Wrong input: %v", input)
		}

		err = tx.Set("parsed_ast", map[string]interface{}{"file": input})
		if err != nil {
			return err
		}

		return tx.Commit()
	}

	// Stage 3: Generate
	stageGenerate := func() error {
		tx, err := ctx.BeginTransaction()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		ast, ok := tx.Get("parsed_ast")
		if !ok {
			t.Error("AST not found")
			return nil
		}

		_ = ast.(map[string]interface{}) // Verify it's the right type
		err = tx.Set("generated_code", "func NewUser() {}")
		if err != nil {
			return err
		}

		return tx.Commit()
	}

	// Execute pipeline
	if err := stageInput(); err != nil {
		t.Fatalf("Input stage failed: %v", err)
	}

	if err := stageParse(); err != nil {
		t.Fatalf("Parse stage failed: %v", err)
	}

	if err := stageGenerate(); err != nil {
		t.Fatalf("Generate stage failed: %v", err)
	}

	// Verify final state
	if code, ok := ctx.Get("generated_code"); !ok || code != "func NewUser() {}" {
		t.Errorf("Generated code not in context: %v", code)
	}
}

// TestTransactionRollbackRecovery tests rollback and recovery
func TestTransactionRollbackRecovery(t *testing.T) {
	ctx := newTestContext()

	// Set initial state
	ctx.Set("version", 1)
	ctx.Set("data", "original")

	// First transaction that fails
	tx1, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	err = tx1.Set("version", 2)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	err = tx1.Set("data", "modified_by_tx1")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Simulate error and rollback
	err = tx1.Rollback()
	if err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	// Verify original data still exists
	version, _ := ctx.Get("version")
	if version != 1 {
		t.Errorf("Version should be 1 after rollback, got %v", version)
	}

	data, _ := ctx.Get("data")
	if data != "original" {
		t.Errorf("Data should be 'original' after rollback, got %v", data)
	}

	// Second transaction that succeeds
	tx2, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}
	defer tx2.Rollback()

	err = tx2.Set("version", 2)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	err = tx2.Set("data", "modified_by_tx2")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	err = tx2.Commit()
	if err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// Verify new state
	version, _ = ctx.Get("version")
	if version != 2 {
		t.Errorf("Version should be 2 after commit, got %v", version)
	}

	data, _ = ctx.Get("data")
	if data != "modified_by_tx2" {
		t.Errorf("Data should be 'modified_by_tx2' after commit, got %v", data)
	}
}

// TestTransactionErrorPropagation tests error handling in complex scenarios
func TestTransactionErrorPropagation(t *testing.T) {
	ctx := newTestContext()

	// Simulate a module that might fail
	processData := func(tx *Transaction) error {
		if err := tx.Set("step1", "data1"); err != nil {
			return err
		}

		// Simulate error condition
		return nil // In real scenario, this might return an error
	}

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}
	defer tx.Rollback()

	if err := processData(tx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// Verify state
	if val, ok := ctx.Get("step1"); !ok || val != "data1" {
		t.Error("Data not properly committed")
	}
}

// TestTransactionConcurrentModules tests multiple modules using transactions
func TestTransactionConcurrentModules(t *testing.T) {
	ctx := newTestContext()

	// Module 1: Parser
	parserWork := func(id int) error {
		tx, err := ctx.BeginTransaction()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		key := "parse_result_" + string(rune(id+'0'))
		if err := tx.Set(key, "parsed"); err != nil {
			return err
		}

		return tx.Commit()
	}

	// Module 2: Validator
	validatorWork := func(id int) error {
		tx, err := ctx.BeginTransaction()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		key := "validation_result_" + string(rune(id+'0'))
		if err := tx.Set(key, "valid"); err != nil {
			return err
		}

		return tx.Commit()
	}

	// Run concurrently
	var wg sync.WaitGroup
	errors := make(chan error, 10)

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if err := parserWork(idx); err != nil {
				errors <- err
			}
		}(i)
	}

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if err := validatorWork(idx); err != nil {
				errors <- err
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		if err != nil {
			t.Errorf("Module error: %v", err)
		}
	}

	// Verify all results
	for i := 0; i < 5; i++ {
		key := "parse_result_" + string(rune(i+'0'))
		if val, ok := ctx.Get(key); !ok || val != "parsed" {
			t.Errorf("Parser result missing or wrong for id %d", i)
		}

		key = "validation_result_" + string(rune(i+'0'))
		if val, ok := ctx.Get(key); !ok || val != "valid" {
			t.Errorf("Validator result missing or wrong for id %d", i)
		}
	}
}

// TestTransactionLargePayload tests transaction with large data
func TestTransactionLargePayload(t *testing.T) {
	ctx := newTestContext()

	// Create large data structure
	largeData := make(map[string]interface{})
	for i := 0; i < 1000; i++ {
		largeData["key_"+string(rune(i))] = "value_" + string(rune(i))
	}

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}
	defer tx.Rollback()

	if err := tx.Set("large_data", largeData); err != nil {
		t.Fatalf("Set large data failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// Verify
	val, ok := ctx.Get("large_data")
	if !ok {
		t.Error("Large data not found in context")
		return
	}

	retrievedData := val.(map[string]interface{})
	if len(retrievedData) != 1000 {
		t.Errorf("Expected 1000 items, got %d", len(retrievedData))
	}
}

// BenchmarkTransactionModuleSequence benchmarks a typical module sequence
func BenchmarkTransactionModuleSequence(b *testing.B) {
	ctx := newTestContext()

	for i := 0; i < b.N; i++ {
		// Parser
		tx1, _ := ctx.BeginTransaction()
		tx1.Set("models", []string{"User", "Post"})
		tx1.Commit()

		// Validator
		tx2, _ := ctx.BeginTransaction()
		tx2.Get("models")
		tx2.Set("valid", true)
		tx2.Commit()

		// Generator
		tx3, _ := ctx.BeginTransaction()
		tx3.Get("valid")
		tx3.Set("output", "code")
		tx3.Commit()
	}
}
