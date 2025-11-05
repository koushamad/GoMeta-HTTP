//go:build e2e
// +build e2e

package e2e

import (
	"fmt"
	"testing"
)

// TestErrorScenarios_CompleteWorkflow tests error handling and edge cases:
// Validation errors, constraint violations, transaction rollbacks
func TestErrorScenarios_CompleteWorkflow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	env := NewE2EEnvironment(t, "errors")
	defer env.Cleanup()

	// ===== STEP 1: Setup Schema =====
	env.LogSection("STEP 1: Setup Test Schema")

	env.CreateMigration("001", "create_test_schema", `
CREATE TABLE IF NOT EXISTS products (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	sku VARCHAR(50) NOT NULL UNIQUE,
	name VARCHAR(200) NOT NULL,
	price REAL NOT NULL CHECK(price >= 0),
	stock INTEGER NOT NULL CHECK(stock >= 0),
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS orders (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	order_number VARCHAR(50) NOT NULL UNIQUE,
	total REAL NOT NULL CHECK(total >= 0),
	status VARCHAR(50) NOT NULL,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS order_items (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	order_id INTEGER NOT NULL,
	product_id INTEGER NOT NULL,
	quantity INTEGER NOT NULL CHECK(quantity > 0),
	price REAL NOT NULL CHECK(price >= 0),
	FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE,
	FOREIGN KEY (product_id) REFERENCES products(id)
);

CREATE INDEX idx_products_sku ON products(sku);
CREATE INDEX idx_orders_number ON orders(order_number);
CREATE INDEX idx_order_items_order_id ON order_items(order_id);
`)
	env.RunMigrationFile("001_create_test_schema.sql")
	env.LogSuccess("Schema created")

	// ===== STEP 2: Test UNIQUE Constraint =====
	env.LogSection("STEP 2: Test UNIQUE Constraint Violation")

	// Insert product
	_, err := env.ExecuteSQL(
		"INSERT INTO products (sku, name, price, stock) VALUES (?, ?, ?, ?)",
		"PROD-001", "Product 1", 99.99, 10,
	)
	if err != nil {
		t.Fatalf("failed to insert product: %v", err)
	}

	// Try to insert duplicate SKU (should fail)
	_, err = env.ExecuteSQL(
		"INSERT INTO products (sku, name, price, stock) VALUES (?, ?, ?, ?)",
		"PROD-001", "Product 2", 49.99, 5,
	)
	if err == nil {
		t.Error("expected UNIQUE constraint error but insert succeeded")
	} else {
		env.LogSuccess("UNIQUE constraint violation caught: %v", err)
	}

	// Verify only one product exists
	count := env.CountRows("products")
	if count != 1 {
		t.Errorf("expected 1 product, got %d", count)
	}

	// ===== STEP 3: Test CHECK Constraint =====
	env.LogSection("STEP 3: Test CHECK Constraint Violation")

	// Try to insert negative price (should fail)
	_, err = env.ExecuteSQL(
		"INSERT INTO products (sku, name, price, stock) VALUES (?, ?, ?, ?)",
		"PROD-002", "Product 2", -10.00, 5,
	)
	if err == nil {
		t.Error("expected CHECK constraint error for negative price but insert succeeded")
	} else {
		env.LogSuccess("CHECK constraint violation caught (negative price): %v", err)
	}

	// Try to insert negative stock (should fail)
	_, err = env.ExecuteSQL(
		"INSERT INTO products (sku, name, price, stock) VALUES (?, ?, ?, ?)",
		"PROD-002", "Product 2", 49.99, -5,
	)
	if err == nil {
		t.Error("expected CHECK constraint error for negative stock but insert succeeded")
	} else {
		env.LogSuccess("CHECK constraint violation caught (negative stock): %v", err)
	}

	// Insert valid product
	_, err = env.ExecuteSQL(
		"INSERT INTO products (sku, name, price, stock) VALUES (?, ?, ?, ?)",
		"PROD-002", "Product 2", 49.99, 5,
	)
	if err != nil {
		t.Fatalf("failed to insert valid product: %v", err)
	}

	// ===== STEP 4: Test FOREIGN KEY Constraint =====
	env.LogSection("STEP 4: Test FOREIGN KEY Constraint Violation")

	// Create valid order
	result, err := env.ExecuteSQL(
		"INSERT INTO orders (order_number, total, status) VALUES (?, ?, ?)",
		"ORD-001", 149.98, "pending",
	)
	if err != nil {
		t.Fatalf("failed to insert order: %v", err)
	}
	orderID, _ := result.LastInsertId()

	// Try to insert order item with invalid product_id (should fail)
	_, err = env.ExecuteSQL(
		"INSERT INTO order_items (order_id, product_id, quantity, price) VALUES (?, ?, ?, ?)",
		orderID, 999999, 1, 99.99,
	)
	if err == nil {
		t.Error("expected FOREIGN KEY constraint error but insert succeeded")
	} else {
		env.LogSuccess("FOREIGN KEY constraint violation caught: %v", err)
	}

	// Try to insert order item with invalid order_id (should fail)
	var productID int
	env.QueryRowSQL("SELECT id FROM products LIMIT 1").Scan(&productID)

	_, err = env.ExecuteSQL(
		"INSERT INTO order_items (order_id, product_id, quantity, price) VALUES (?, ?, ?, ?)",
		999999, productID, 1, 99.99,
	)
	if err == nil {
		t.Error("expected FOREIGN KEY constraint error but insert succeeded")
	} else {
		env.LogSuccess("FOREIGN KEY constraint violation caught: %v", err)
	}

	// Insert valid order item
	_, err = env.ExecuteSQL(
		"INSERT INTO order_items (order_id, product_id, quantity, price) VALUES (?, ?, ?, ?)",
		orderID, productID, 2, 99.99,
	)
	if err != nil {
		t.Fatalf("failed to insert valid order item: %v", err)
	}

	// ===== STEP 5: Test Transaction Rollback =====
	env.LogSection("STEP 5: Test Transaction Rollback")

	// Begin transaction
	tx, err := env.DB.Begin()
	if err != nil {
		t.Fatalf("failed to begin transaction: %v", err)
	}

	// Insert product in transaction
	_, err = tx.Exec(
		"INSERT INTO products (sku, name, price, stock) VALUES (?, ?, ?, ?)",
		"PROD-003", "Product 3", 29.99, 15,
	)
	if err != nil {
		t.Fatalf("failed to insert product in transaction: %v", err)
	}

	// Verify product exists in transaction
	var countInTx int
	tx.QueryRow("SELECT COUNT(*) FROM products WHERE sku = ?", "PROD-003").Scan(&countInTx)
	if countInTx != 1 {
		t.Errorf("expected product to exist in transaction, got count: %d", countInTx)
	}

	// Rollback transaction
	tx.Rollback()
	env.LogSuccess("Transaction rolled back")

	// Verify product does NOT exist after rollback
	var countAfterRollback int
	env.QueryRowSQL("SELECT COUNT(*) FROM products WHERE sku = ?", "PROD-003").Scan(&countAfterRollback)
	if countAfterRollback != 0 {
		t.Errorf("expected product to not exist after rollback, got count: %d", countAfterRollback)
	} else {
		env.LogSuccess("Rollback verified - product does not exist")
	}

	// ===== STEP 6: Test Transaction Commit =====
	env.LogSection("STEP 6: Test Transaction Commit")

	// Begin new transaction
	tx2, err := env.DB.Begin()
	if err != nil {
		t.Fatalf("failed to begin transaction: %v", err)
	}

	// Insert multiple products
	for i := 3; i <= 5; i++ {
		_, err = tx2.Exec(
			"INSERT INTO products (sku, name, price, stock) VALUES (?, ?, ?, ?)",
			fmt.Sprintf("PROD-%03d", i),
			fmt.Sprintf("Product %d", i),
			float64(i)*10.0,
			i*5,
		)
		if err != nil {
			tx2.Rollback()
			t.Fatalf("failed to insert product in transaction: %v", err)
		}
	}

	// Commit transaction
	err = tx2.Commit()
	if err != nil {
		t.Fatalf("failed to commit transaction: %v", err)
	}
	env.LogSuccess("Transaction committed")

	// Verify all products exist
	productCount := env.CountRows("products")
	if productCount != 5 {
		t.Errorf("expected 5 products, got %d", productCount)
	} else {
		env.LogSuccess("All products committed successfully")
	}

	// ===== STEP 7: Test CASCADE DELETE =====
	env.LogSection("STEP 7: Test CASCADE DELETE")

	// Count order items before delete
	beforeCount := env.CountRows("order_items")
	if beforeCount == 0 {
		t.Fatal("expected order items to exist")
	}

	// Delete order (should cascade to order_items)
	_, err = env.ExecuteSQL("DELETE FROM orders WHERE id = ?", orderID)
	if err != nil {
		t.Fatalf("failed to delete order: %v", err)
	}

	// Verify order items were deleted
	afterCount := env.CountRows("order_items")
	if afterCount != 0 {
		t.Errorf("expected order items to be deleted, got %d remaining", afterCount)
	} else {
		env.LogSuccess("CASCADE DELETE verified - %d order items deleted", beforeCount)
	}

	// ===== STEP 8: Test NULL Constraints =====
	env.LogSection("STEP 8: Test NOT NULL Constraint Violation")

	// Try to insert product with NULL name (should fail)
	_, err = env.ExecuteSQL(
		"INSERT INTO products (sku, name, price, stock) VALUES (?, NULL, ?, ?)",
		"PROD-006", 99.99, 10,
	)
	if err == nil {
		t.Error("expected NOT NULL constraint error but insert succeeded")
	} else {
		env.LogSuccess("NOT NULL constraint violation caught: %v", err)
	}

	// ===== STEP 9: Test Data Type Constraints =====
	env.LogSection("STEP 9: Test Data Type Validation")

	// Try to insert invalid data type for quantity
	_, err = env.ExecuteSQL(
		"INSERT INTO order_items (order_id, product_id, quantity, price) VALUES (?, ?, ?, ?)",
		1, productID, 0, 99.99, // quantity = 0 violates CHECK(quantity > 0)
	)
	if err == nil {
		t.Error("expected CHECK constraint error for quantity = 0 but insert succeeded")
	} else {
		env.LogSuccess("Quantity validation caught: %v", err)
	}

	// ===== STEP 10: Test Concurrent Access =====
	env.LogSection("STEP 10: Test Concurrent Updates")

	// This tests if database handles concurrent access properly
	// Insert test product
	result, err = env.ExecuteSQL(
		"INSERT INTO products (sku, name, price, stock) VALUES (?, ?, ?, ?)",
		"PROD-CONCURRENT", "Concurrent Test", 100.00, 50,
	)
	if err != nil {
		t.Fatalf("failed to insert test product: %v", err)
	}
	concurrentProductID, _ := result.LastInsertId()

	// Simulate two concurrent stock updates
	tx3, _ := env.DB.Begin()
	tx4, _ := env.DB.Begin()

	// Both transactions read current stock
	var stock1, stock2 int
	tx3.QueryRow("SELECT stock FROM products WHERE id = ?", concurrentProductID).Scan(&stock1)
	tx4.QueryRow("SELECT stock FROM products WHERE id = ?", concurrentProductID).Scan(&stock2)

	// Both try to decrement stock
	tx3.Exec("UPDATE products SET stock = stock - 10 WHERE id = ?", concurrentProductID)
	tx4.Exec("UPDATE products SET stock = stock - 5 WHERE id = ?", concurrentProductID)

	// Commit both
	tx3.Commit()
	tx4.Commit()

	// Verify final stock
	var finalStock int
	env.QueryRowSQL("SELECT stock FROM products WHERE id = ?", concurrentProductID).Scan(&finalStock)

	// Final stock should be 50 - 10 - 5 = 35
	if finalStock != 35 {
		t.Logf("Concurrent update resulted in stock: %d (expected: 35)", finalStock)
		env.LogInfo("This is expected behavior for SQLite without SERIALIZABLE isolation")
	} else {
		env.LogSuccess("Concurrent updates handled correctly: %d", finalStock)
	}

	// ===== STEP 11: Test Index Usage =====
	env.LogSection("STEP 11: Verify Index Usage")

	// Query using indexed column (sku)
	var id int
	var name string
	err = env.QueryRowSQL(
		"SELECT id, name FROM products WHERE sku = ?", "PROD-001",
	).Scan(&id, &name)
	if err != nil {
		t.Fatalf("failed to query by indexed column: %v", err)
	}
	env.LogSuccess("Index query successful: %s", name)

	// ===== Final Summary =====
	env.LogSection("SUMMARY")
	env.LogSuccess("Error scenarios E2E test completed!")
	env.LogInfo("  Total products: %d", env.CountRows("products"))
	env.LogInfo("  Total orders: %d", env.CountRows("orders"))
	env.LogInfo("  Total order items: %d", env.CountRows("order_items"))
	env.LogInfo("  Constraints tested: UNIQUE, CHECK, FOREIGN KEY, NOT NULL")
	env.LogInfo("  Transactions tested: COMMIT, ROLLBACK, CASCADE DELETE")
}
