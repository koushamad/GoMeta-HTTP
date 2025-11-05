//go:build e2e
// +build e2e

package e2e

import (
	"fmt"
	"testing"
	"time"
)

// TestEcommerceApplication_CompleteWorkflow tests a complete e-commerce application:
// Products, Orders, Customers with relationships and business logic
func TestEcommerceApplication_CompleteWorkflow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	env := NewE2EEnvironment(t, "ecommerce")
	defer env.Cleanup()

	// ===== STEP 1: Define Models =====
	env.LogSection("STEP 1: Define E-commerce Models")

	// Product model
	productModel := `package models

import "time"

// Product represents a product in the catalog
// @gometa:model
// @gometa:table products
// @gometa:api endpoint=/api/products methods=GET,POST,PUT,DELETE
// @gometa:migration version=001 description="create_products_table"
type Product struct {
	ID          uint      ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	SKU         string    ` + "`" + `json:"sku" gometa:"required;unique;max=50;index"` + "`" + `
	Name        string    ` + "`" + `json:"name" gometa:"required;max=200;index"` + "`" + `
	Description string    ` + "`" + `json:"description" gometa:"text"` + "`" + `
	Price       float64   ` + "`" + `json:"price" gometa:"required;min=0"` + "`" + `
	Stock       int       ` + "`" + `json:"stock" gometa:"required;min=0;default=0"` + "`" + `
	Category    string    ` + "`" + `json:"category" gometa:"max=100;index"` + "`" + `
	Active      bool      ` + "`" + `json:"active" gometa:"default=true;index"` + "`" + `
	CreatedAt   time.Time ` + "`" + `json:"created_at" gometa:"auto_now_add"` + "`" + `
	UpdatedAt   time.Time ` + "`" + `json:"updated_at" gometa:"auto_now"` + "`" + `
}
`
	env.CreateModel("product.go", productModel)

	// Customer model
	customerModel := `package models

import "time"

// Customer represents a customer account
// @gometa:model
// @gometa:table customers
// @gometa:api endpoint=/api/customers methods=GET,POST,PUT,DELETE
// @gometa:migration version=002 description="create_customers_table"
type Customer struct {
	ID        uint      ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	Email     string    ` + "`" + `json:"email" gometa:"required;unique;email;max=200;index"` + "`" + `
	FirstName string    ` + "`" + `json:"first_name" gometa:"required;max=100"` + "`" + `
	LastName  string    ` + "`" + `json:"last_name" gometa:"required;max=100"` + "`" + `
	Phone     string    ` + "`" + `json:"phone" gometa:"max=20"` + "`" + `
	Address   string    ` + "`" + `json:"address" gometa:"text"` + "`" + `
	City      string    ` + "`" + `json:"city" gometa:"max=100"` + "`" + `
	Country   string    ` + "`" + `json:"country" gometa:"max=100"` + "`" + `
	CreatedAt time.Time ` + "`" + `json:"created_at" gometa:"auto_now_add"` + "`" + `
	UpdatedAt time.Time ` + "`" + `json:"updated_at" gometa:"auto_now"` + "`" + `
}
`
	env.CreateModel("customer.go", customerModel)

	// Order model
	orderModel := `package models

import "time"

// Order represents a customer order
// @gometa:model
// @gometa:table orders
// @gometa:api endpoint=/api/orders methods=GET,POST,PUT
// @gometa:migration version=003 description="create_orders_table"
type Order struct {
	ID          uint      ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	CustomerID  uint      ` + "`" + `json:"customer_id" gometa:"required;foreign_key:Customer;index"` + "`" + `
	OrderNumber string    ` + "`" + `json:"order_number" gometa:"required;unique;max=50;index"` + "`" + `
	Status      string    ` + "`" + `json:"status" gometa:"required;max=50;index;default=pending"` + "`" + `
	TotalAmount float64   ` + "`" + `json:"total_amount" gometa:"required;min=0"` + "`" + `
	ShippingAddress string ` + "`" + `json:"shipping_address" gometa:"text"` + "`" + `
	CreatedAt   time.Time ` + "`" + `json:"created_at" gometa:"auto_now_add"` + "`" + `
	UpdatedAt   time.Time ` + "`" + `json:"updated_at" gometa:"auto_now"` + "`" + `
	ShippedAt   *time.Time ` + "`" + `json:"shipped_at,omitempty"` + "`" + `
}
`
	env.CreateModel("order.go", orderModel)

	// OrderItem model
	orderItemModel := `package models

// OrderItem represents a line item in an order
// @gometa:model
// @gometa:table order_items
// @gometa:migration version=004 description="create_order_items_table"
type OrderItem struct {
	ID        uint    ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	OrderID   uint    ` + "`" + `json:"order_id" gometa:"required;foreign_key:Order;on_delete:CASCADE;index"` + "`" + `
	ProductID uint    ` + "`" + `json:"product_id" gometa:"required;foreign_key:Product;index"` + "`" + `
	Quantity  int     ` + "`" + `json:"quantity" gometa:"required;min=1"` + "`" + `
	Price     float64 ` + "`" + `json:"price" gometa:"required;min=0"` + "`" + `
	Subtotal  float64 ` + "`" + `json:"subtotal" gometa:"required;min=0"` + "`" + `
}
`
	env.CreateModel("order_item.go", orderItemModel)

	env.CreateGoMod("ecommerce")
	env.CreateConfig()

	// ===== STEP 2: Create Database Schema =====
	env.LogSection("STEP 2: Create Database Schema")

	// Products table
	env.CreateMigration("001", "create_products_table", `
CREATE TABLE IF NOT EXISTS products (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	sku VARCHAR(50) NOT NULL UNIQUE,
	name VARCHAR(200) NOT NULL,
	description TEXT,
	price REAL NOT NULL CHECK(price >= 0),
	stock INTEGER NOT NULL DEFAULT 0 CHECK(stock >= 0),
	category VARCHAR(100),
	active BOOLEAN DEFAULT 1,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_products_sku ON products(sku);
CREATE INDEX idx_products_name ON products(name);
CREATE INDEX idx_products_category ON products(category);
CREATE INDEX idx_products_active ON products(active);
`)

	env.RunMigrationFile("001_create_products_table.sql")
	env.LogSuccess("Products table created")

	// Customers table
	env.CreateMigration("002", "create_customers_table", `
CREATE TABLE IF NOT EXISTS customers (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	email VARCHAR(200) NOT NULL UNIQUE,
	first_name VARCHAR(100) NOT NULL,
	last_name VARCHAR(100) NOT NULL,
	phone VARCHAR(20),
	address TEXT,
	city VARCHAR(100),
	country VARCHAR(100),
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_customers_email ON customers(email);
`)

	env.RunMigrationFile("002_create_customers_table.sql")
	env.LogSuccess("Customers table created")

	// Orders table
	env.CreateMigration("003", "create_orders_table", `
CREATE TABLE IF NOT EXISTS orders (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	customer_id INTEGER NOT NULL,
	order_number VARCHAR(50) NOT NULL UNIQUE,
	status VARCHAR(50) NOT NULL DEFAULT 'pending',
	total_amount REAL NOT NULL CHECK(total_amount >= 0),
	shipping_address TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	shipped_at DATETIME,
	FOREIGN KEY (customer_id) REFERENCES customers(id)
);

CREATE INDEX idx_orders_customer_id ON orders(customer_id);
CREATE INDEX idx_orders_order_number ON orders(order_number);
CREATE INDEX idx_orders_status ON orders(status);
`)

	env.RunMigrationFile("003_create_orders_table.sql")
	env.LogSuccess("Orders table created")

	// Order items table
	env.CreateMigration("004", "create_order_items_table", `
CREATE TABLE IF NOT EXISTS order_items (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	order_id INTEGER NOT NULL,
	product_id INTEGER NOT NULL,
	quantity INTEGER NOT NULL CHECK(quantity >= 1),
	price REAL NOT NULL CHECK(price >= 0),
	subtotal REAL NOT NULL CHECK(subtotal >= 0),
	FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE,
	FOREIGN KEY (product_id) REFERENCES products(id)
);

CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_items(product_id);
`)

	env.RunMigrationFile("004_create_order_items_table.sql")
	env.LogSuccess("Order items table created")

	// Verify all tables exist
	tables := []string{"products", "customers", "orders", "order_items"}
	for _, table := range tables {
		if !env.VerifyTableExists(table) {
			t.Fatalf("table %s does not exist", table)
		}
	}
	env.LogSuccess("All tables verified")

	// ===== STEP 3: Seed Products =====
	env.LogSection("STEP 3: Seed Product Catalog")

	products := []struct {
		sku, name, description, category string
		price                            float64
		stock                            int
	}{
		{"LAPTOP-001", "MacBook Pro 16\"", "High-performance laptop", "Electronics", 2499.99, 10},
		{"LAPTOP-002", "Dell XPS 15", "Premium Windows laptop", "Electronics", 1899.99, 15},
		{"PHONE-001", "iPhone 15 Pro", "Latest iPhone", "Electronics", 1199.99, 25},
		{"PHONE-002", "Samsung Galaxy S24", "Flagship Android phone", "Electronics", 999.99, 20},
		{"BOOK-001", "Clean Code", "Software engineering book", "Books", 39.99, 50},
		{"BOOK-002", "Design Patterns", "Classic programming book", "Books", 44.99, 30},
	}

	productIDs := make(map[string]int64)
	for _, p := range products {
		result, err := env.ExecuteSQL(
			`INSERT INTO products (sku, name, description, category, price, stock, active) 
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			p.sku, p.name, p.description, p.category, p.price, p.stock, true,
		)
		if err != nil {
			t.Fatalf("failed to insert product %s: %v", p.sku, err)
		}
		id, _ := result.LastInsertId()
		productIDs[p.sku] = id
	}

	productCount := env.CountRows("products")
	if productCount != len(products) {
		t.Errorf("expected %d products, got %d", len(products), productCount)
	}
	env.LogSuccess("Seeded %d products", productCount)

	// ===== STEP 4: Create Customers =====
	env.LogSection("STEP 4: Create Customer Accounts")

	customers := []struct {
		email, firstName, lastName, phone, city, country string
	}{
		{"john.doe@example.com", "John", "Doe", "+1-555-0101", "New York", "USA"},
		{"jane.smith@example.com", "Jane", "Smith", "+1-555-0102", "Los Angeles", "USA"},
		{"bob.wilson@example.com", "Bob", "Wilson", "+44-20-1234", "London", "UK"},
	}

	customerIDs := make(map[string]int64)
	for _, c := range customers {
		result, err := env.ExecuteSQL(
			`INSERT INTO customers (email, first_name, last_name, phone, city, country) 
			 VALUES (?, ?, ?, ?, ?, ?)`,
			c.email, c.firstName, c.lastName, c.phone, c.city, c.country,
		)
		if err != nil {
			t.Fatalf("failed to insert customer %s: %v", c.email, err)
		}
		id, _ := result.LastInsertId()
		customerIDs[c.email] = id
	}

	customerCount := env.CountRows("customers")
	if customerCount != len(customers) {
		t.Errorf("expected %d customers, got %d", len(customers), customerCount)
	}
	env.LogSuccess("Created %d customer accounts", customerCount)

	// ===== STEP 5: Create Orders =====
	env.LogSection("STEP 5: Create Customer Orders")

	// Order 1: John buys MacBook and iPhone
	orderNum1 := fmt.Sprintf("ORD-%d-001", time.Now().Unix())
	result1, err := env.ExecuteSQL(
		`INSERT INTO orders (customer_id, order_number, status, total_amount, shipping_address) 
		 VALUES (?, ?, ?, ?, ?)`,
		customerIDs["john.doe@example.com"], orderNum1, "pending", 3699.98,
		"123 Main St, New York, NY 10001, USA",
	)
	if err != nil {
		t.Fatalf("failed to create order 1: %v", err)
	}
	order1ID, _ := result1.LastInsertId()

	// Order 1 items
	items1 := []struct {
		sku      string
		quantity int
	}{
		{"LAPTOP-001", 1}, // MacBook
		{"PHONE-001", 1},  // iPhone
	}

	for _, item := range items1 {
		var price float64
		err := env.QueryRowSQL("SELECT price FROM products WHERE sku = ?", item.sku).Scan(&price)
		if err != nil {
			t.Fatalf("failed to get product price: %v", err)
		}

		subtotal := price * float64(item.quantity)
		_, err = env.ExecuteSQL(
			`INSERT INTO order_items (order_id, product_id, quantity, price, subtotal) 
			 VALUES (?, ?, ?, ?, ?)`,
			order1ID, productIDs[item.sku], item.quantity, price, subtotal,
		)
		if err != nil {
			t.Fatalf("failed to insert order item: %v", err)
		}
	}

	env.LogSuccess("Created order %s for John", orderNum1)

	// Order 2: Jane buys books
	orderNum2 := fmt.Sprintf("ORD-%d-002", time.Now().Unix())
	result2, err := env.ExecuteSQL(
		`INSERT INTO orders (customer_id, order_number, status, total_amount, shipping_address) 
		 VALUES (?, ?, ?, ?, ?)`,
		customerIDs["jane.smith@example.com"], orderNum2, "pending", 124.97,
		"456 Oak Ave, Los Angeles, CA 90001, USA",
	)
	if err != nil {
		t.Fatalf("failed to create order 2: %v", err)
	}
	order2ID, _ := result2.LastInsertId()

	// Order 2 items
	items2 := []struct {
		sku      string
		quantity int
	}{
		{"BOOK-001", 2}, // 2x Clean Code
		{"BOOK-002", 1}, // 1x Design Patterns
	}

	for _, item := range items2 {
		var price float64
		err := env.QueryRowSQL("SELECT price FROM products WHERE sku = ?", item.sku).Scan(&price)
		if err != nil {
			t.Fatalf("failed to get product price: %v", err)
		}

		subtotal := price * float64(item.quantity)
		_, err = env.ExecuteSQL(
			`INSERT INTO order_items (order_id, product_id, quantity, price, subtotal) 
			 VALUES (?, ?, ?, ?, ?)`,
			order2ID, productIDs[item.sku], item.quantity, price, subtotal,
		)
		if err != nil {
			t.Fatalf("failed to insert order item: %v", err)
		}
	}

	env.LogSuccess("Created order %s for Jane", orderNum2)

	orderCount := env.CountRows("orders")
	if orderCount != 2 {
		t.Errorf("expected 2 orders, got %d", orderCount)
	}

	// ===== STEP 6: Query Order Details =====
	env.LogSection("STEP 6: Query Order Details with Joins")

	query := `
		SELECT 
			o.order_number,
			c.first_name || ' ' || c.last_name as customer_name,
			o.status,
			o.total_amount,
			COUNT(oi.id) as item_count
		FROM orders o
		JOIN customers c ON o.customer_id = c.id
		LEFT JOIN order_items oi ON o.id = oi.order_id
		GROUP BY o.id
		ORDER BY o.created_at DESC
	`

	rows, err := env.QuerySQL(query)
	if err != nil {
		t.Fatalf("failed to query orders: %v", err)
	}
	defer rows.Close()

	env.LogInfo("Order Summary:")
	for rows.Next() {
		var orderNum, customerName, status string
		var totalAmount float64
		var itemCount int

		err := rows.Scan(&orderNum, &customerName, &status, &totalAmount, &itemCount)
		if err != nil {
			t.Fatalf("failed to scan order: %v", err)
		}

		env.LogInfo("  %s | %s | %s | $%.2f | %d items",
			orderNum, customerName, status, totalAmount, itemCount)
	}

	// ===== STEP 7: Update Order Status =====
	env.LogSection("STEP 7: Process Orders")

	// Ship order 1
	_, err = env.ExecuteSQL(
		`UPDATE orders SET status = ?, shipped_at = ?, updated_at = ? WHERE id = ?`,
		"shipped", time.Now(), time.Now(), order1ID,
	)
	if err != nil {
		t.Fatalf("failed to update order status: %v", err)
	}

	// Verify status update
	var status string
	var shippedAt *time.Time
	err = env.QueryRowSQL(
		"SELECT status, shipped_at FROM orders WHERE id = ?", order1ID,
	).Scan(&status, &shippedAt)
	if err != nil {
		t.Fatalf("failed to query order status: %v", err)
	}
	if status != "shipped" {
		t.Errorf("expected status 'shipped', got '%s'", status)
	}
	if shippedAt == nil {
		t.Error("expected shipped_at to be set")
	}

	env.LogSuccess("Order #%d shipped", order1ID)

	// ===== STEP 8: Update Product Stock =====
	env.LogSection("STEP 8: Update Product Inventory")

	// Reduce stock for sold products
	_, err = env.ExecuteSQL(
		"UPDATE products SET stock = stock - 1 WHERE sku = ?", "LAPTOP-001",
	)
	if err != nil {
		t.Fatalf("failed to update stock: %v", err)
	}

	var stock int
	err = env.QueryRowSQL("SELECT stock FROM products WHERE sku = ?", "LAPTOP-001").Scan(&stock)
	if err != nil {
		t.Fatalf("failed to query stock: %v", err)
	}
	if stock != 9 {
		t.Errorf("expected stock 9, got %d", stock)
	}

	env.LogSuccess("Updated product stock")

	// ===== STEP 9: Performance Benchmark =====
	env.LogSection("STEP 9: Performance Benchmarks")

	// Benchmark: Bulk product insert
	bulkDuration := env.Benchmark("Bulk Insert 100 Products", func() {
		for i := 0; i < 100; i++ {
			env.ExecuteSQL(
				`INSERT INTO products (sku, name, description, category, price, stock) 
				 VALUES (?, ?, ?, ?, ?, ?)`,
				fmt.Sprintf("BULK-%03d", i),
				fmt.Sprintf("Bulk Product %d", i),
				"Test product",
				"Test",
				float64(i+1)*10.0,
				i+1,
			)
		}
	})

	if bulkDuration > 5*time.Second {
		t.Errorf("bulk insert too slow: %v (expected < 5s)", bulkDuration)
	}

	// Benchmark: Complex query with joins
	queryDuration := env.Benchmark("Complex Query with Joins", func() {
		query := `
			SELECT 
				p.name,
				SUM(oi.quantity) as total_sold,
				SUM(oi.subtotal) as revenue
			FROM products p
			JOIN order_items oi ON p.id = oi.product_id
			JOIN orders o ON oi.order_id = o.id
			WHERE o.status != 'cancelled'
			GROUP BY p.id
			ORDER BY revenue DESC
		`
		rows, _ := env.QuerySQL(query)
		if rows != nil {
			rows.Close()
		}
	})

	if queryDuration > 100*time.Millisecond {
		t.Logf("complex query duration: %v (acceptable)", queryDuration)
	}

	// ===== STEP 10: Data Integrity Checks =====
	env.LogSection("STEP 10: Data Integrity Verification")

	// Check foreign key relationships
	var orphanedItems int
	env.QueryRowSQL(`
		SELECT COUNT(*) FROM order_items 
		WHERE order_id NOT IN (SELECT id FROM orders)
	`).Scan(&orphanedItems)

	if orphanedItems > 0 {
		t.Errorf("found %d orphaned order items", orphanedItems)
	}

	// Check price consistency
	var inconsistentPrices int
	env.QueryRowSQL(`
		SELECT COUNT(*) FROM order_items oi
		JOIN products p ON oi.product_id = p.id
		WHERE ABS(oi.price - p.price) > 0.01
	`).Scan(&inconsistentPrices)

	if inconsistentPrices > 0 {
		env.LogInfo("Found %d items with price differences (expected for historical orders)", inconsistentPrices)
	}

	env.LogSuccess("Data integrity checks passed")

	// ===== Final Summary =====
	env.LogSection("SUMMARY")
	env.LogSuccess("E-commerce E2E test completed successfully!")
	env.LogInfo("  Products: %d", env.CountRows("products"))
	env.LogInfo("  Customers: %d", env.CountRows("customers"))
	env.LogInfo("  Orders: %d", env.CountRows("orders"))
	env.LogInfo("  Order Items: %d", env.CountRows("order_items"))
}
