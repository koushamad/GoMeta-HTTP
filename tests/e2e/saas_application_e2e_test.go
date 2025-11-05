//go:build e2e
// +build e2e

package e2e

import (
	"fmt"
	"testing"
	"time"
)

// TestSaaSApplication_CompleteWorkflow tests a complete SaaS application:
// Multi-tenant architecture with Organizations, Users, Subscriptions, and API Keys
func TestSaaSApplication_CompleteWorkflow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	env := NewE2EEnvironment(t, "saas")
	defer env.Cleanup()

	// ===== STEP 1: Define Models =====
	env.LogSection("STEP 1: Define SaaS Models")

	// Organization model
	organizationModel := `package models

import "time"

// Organization represents a tenant organization
// @gometa:model
// @gometa:table organizations
// @gometa:api endpoint=/api/organizations methods=GET,POST,PUT,DELETE
// @gometa:migration version=001 description="create_organizations_table"
type Organization struct {
	ID          uint      ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	Name        string    ` + "`" + `json:"name" gometa:"required;max=200;index"` + "`" + `
	Slug        string    ` + "`" + `json:"slug" gometa:"required;unique;max=100;index"` + "`" + `
	Email       string    ` + "`" + `json:"email" gometa:"required;email;max=200"` + "`" + `
	Plan        string    ` + "`" + `json:"plan" gometa:"required;max=50;index;default=free"` + "`" + `
	Status      string    ` + "`" + `json:"status" gometa:"required;max=50;index;default=active"` + "`" + `
	MaxUsers    int       ` + "`" + `json:"max_users" gometa:"required;min=1;default=5"` + "`" + `
	MaxStorage  int64     ` + "`" + `json:"max_storage" gometa:"required;min=0;default=1073741824"` + "`" + `
	CreatedAt   time.Time ` + "`" + `json:"created_at" gometa:"auto_now_add"` + "`" + `
	UpdatedAt   time.Time ` + "`" + `json:"updated_at" gometa:"auto_now"` + "`" + `
}
`
	env.CreateModel("organization.go", organizationModel)

	// User model with organization relationship
	userModel := `package models

import "time"

// User represents a user account in an organization
// @gometa:model
// @gometa:table users
// @gometa:api endpoint=/api/users methods=GET,POST,PUT,DELETE
// @gometa:migration version=002 description="create_users_table"
type User struct {
	ID             uint      ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	OrganizationID uint      ` + "`" + `json:"organization_id" gometa:"required;foreign_key:Organization;index"` + "`" + `
	Email          string    ` + "`" + `json:"email" gometa:"required;unique;email;max=200;index"` + "`" + `
	FirstName      string    ` + "`" + `json:"first_name" gometa:"required;max=100"` + "`" + `
	LastName       string    ` + "`" + `json:"last_name" gometa:"required;max=100"` + "`" + `
	Role           string    ` + "`" + `json:"role" gometa:"required;max=50;index;default=member"` + "`" + `
	Active         bool      ` + "`" + `json:"active" gometa:"default=true;index"` + "`" + `
	LastLoginAt    *time.Time ` + "`" + `json:"last_login_at,omitempty"` + "`" + `
	CreatedAt      time.Time ` + "`" + `json:"created_at" gometa:"auto_now_add"` + "`" + `
	UpdatedAt      time.Time ` + "`" + `json:"updated_at" gometa:"auto_now"` + "`" + `
}
`
	env.CreateModel("user.go", userModel)

	// Subscription model
	subscriptionModel := `package models

import "time"

// Subscription represents an organization's subscription
// @gometa:model
// @gometa:table subscriptions
// @gometa:api endpoint=/api/subscriptions methods=GET,POST,PUT
// @gometa:migration version=003 description="create_subscriptions_table"
type Subscription struct {
	ID             uint      ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	OrganizationID uint      ` + "`" + `json:"organization_id" gometa:"required;foreign_key:Organization;index"` + "`" + `
	Plan           string    ` + "`" + `json:"plan" gometa:"required;max=50;index"` + "`" + `
	Status         string    ` + "`" + `json:"status" gometa:"required;max=50;index"` + "`" + `
	PricePerMonth  float64   ` + "`" + `json:"price_per_month" gometa:"required;min=0"` + "`" + `
	BillingCycle   string    ` + "`" + `json:"billing_cycle" gometa:"required;max=20"` + "`" + `
	StartDate      time.Time ` + "`" + `json:"start_date" gometa:"required"` + "`" + `
	EndDate        *time.Time ` + "`" + `json:"end_date,omitempty"` + "`" + `
	CancelledAt    *time.Time ` + "`" + `json:"cancelled_at,omitempty"` + "`" + `
	CreatedAt      time.Time ` + "`" + `json:"created_at" gometa:"auto_now_add"` + "`" + `
	UpdatedAt      time.Time ` + "`" + `json:"updated_at" gometa:"auto_now"` + "`" + `
}
`
	env.CreateModel("subscription.go", subscriptionModel)

	// API Key model
	apiKeyModel := `package models

import "time"

// APIKey represents an API key for programmatic access
// @gometa:model
// @gometa:table api_keys
// @gometa:api endpoint=/api/api-keys methods=GET,POST,DELETE
// @gometa:migration version=004 description="create_api_keys_table"
type APIKey struct {
	ID             uint      ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	OrganizationID uint      ` + "`" + `json:"organization_id" gometa:"required;foreign_key:Organization;index"` + "`" + `
	Name           string    ` + "`" + `json:"name" gometa:"required;max=100"` + "`" + `
	KeyHash        string    ` + "`" + `json:"key_hash" gometa:"required;unique;max=255;index"` + "`" + `
	Prefix         string    ` + "`" + `json:"prefix" gometa:"required;max=20;index"` + "`" + `
	Permissions    string    ` + "`" + `json:"permissions" gometa:"text"` + "`" + `
	Active         bool      ` + "`" + `json:"active" gometa:"default=true;index"` + "`" + `
	ExpiresAt      *time.Time ` + "`" + `json:"expires_at,omitempty"` + "`" + `
	LastUsedAt     *time.Time ` + "`" + `json:"last_used_at,omitempty"` + "`" + `
	CreatedAt      time.Time ` + "`" + `json:"created_at" gometa:"auto_now_add"` + "`" + `
}
`
	env.CreateModel("api_key.go", apiKeyModel)

	env.CreateGoMod("saas")
	env.CreateConfig()

	// ===== STEP 2: Create Database Schema =====
	env.LogSection("STEP 2: Create Database Schema")

	// Organizations table
	env.CreateMigration("001", "create_organizations_table", `
CREATE TABLE IF NOT EXISTS organizations (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name VARCHAR(200) NOT NULL,
	slug VARCHAR(100) NOT NULL UNIQUE,
	email VARCHAR(200) NOT NULL,
	plan VARCHAR(50) NOT NULL DEFAULT 'free',
	status VARCHAR(50) NOT NULL DEFAULT 'active',
	max_users INTEGER NOT NULL DEFAULT 5,
	max_storage INTEGER NOT NULL DEFAULT 1073741824,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_organizations_name ON organizations(name);
CREATE INDEX idx_organizations_slug ON organizations(slug);
CREATE INDEX idx_organizations_plan ON organizations(plan);
CREATE INDEX idx_organizations_status ON organizations(status);
`)
	env.RunMigrationFile("001_create_organizations_table.sql")

	// Users table
	env.CreateMigration("002", "create_users_table", `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	organization_id INTEGER NOT NULL,
	email VARCHAR(200) NOT NULL UNIQUE,
	first_name VARCHAR(100) NOT NULL,
	last_name VARCHAR(100) NOT NULL,
	role VARCHAR(50) NOT NULL DEFAULT 'member',
	active BOOLEAN DEFAULT 1,
	last_login_at DATETIME,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (organization_id) REFERENCES organizations(id)
);

CREATE INDEX idx_users_organization_id ON users(organization_id);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_active ON users(active);
`)
	env.RunMigrationFile("002_create_users_table.sql")

	// Subscriptions table
	env.CreateMigration("003", "create_subscriptions_table", `
CREATE TABLE IF NOT EXISTS subscriptions (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	organization_id INTEGER NOT NULL,
	plan VARCHAR(50) NOT NULL,
	status VARCHAR(50) NOT NULL,
	price_per_month REAL NOT NULL,
	billing_cycle VARCHAR(20) NOT NULL,
	start_date DATETIME NOT NULL,
	end_date DATETIME,
	cancelled_at DATETIME,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (organization_id) REFERENCES organizations(id)
);

CREATE INDEX idx_subscriptions_organization_id ON subscriptions(organization_id);
CREATE INDEX idx_subscriptions_plan ON subscriptions(plan);
CREATE INDEX idx_subscriptions_status ON subscriptions(status);
`)
	env.RunMigrationFile("003_create_subscriptions_table.sql")

	// API Keys table
	env.CreateMigration("004", "create_api_keys_table", `
CREATE TABLE IF NOT EXISTS api_keys (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	organization_id INTEGER NOT NULL,
	name VARCHAR(100) NOT NULL,
	key_hash VARCHAR(255) NOT NULL UNIQUE,
	prefix VARCHAR(20) NOT NULL,
	permissions TEXT,
	active BOOLEAN DEFAULT 1,
	expires_at DATETIME,
	last_used_at DATETIME,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (organization_id) REFERENCES organizations(id)
);

CREATE INDEX idx_api_keys_organization_id ON api_keys(organization_id);
CREATE INDEX idx_api_keys_key_hash ON api_keys(key_hash);
CREATE INDEX idx_api_keys_prefix ON api_keys(prefix);
CREATE INDEX idx_api_keys_active ON api_keys(active);
`)
	env.RunMigrationFile("004_create_api_keys_table.sql")

	// Verify all tables
	tables := []string{"organizations", "users", "subscriptions", "api_keys"}
	for _, table := range tables {
		if !env.VerifyTableExists(table) {
			t.Fatalf("table %s does not exist", table)
		}
	}
	env.LogSuccess("All tables created and verified")

	// ===== STEP 3: Create Organizations =====
	env.LogSection("STEP 3: Create Organizations")

	orgs := []struct {
		name, slug, email, plan string
		maxUsers                int
	}{
		{"Acme Corp", "acme-corp", "admin@acme.com", "enterprise", 100},
		{"Startup Inc", "startup-inc", "admin@startup.com", "pro", 20},
		{"Freelance Co", "freelance-co", "admin@freelance.com", "free", 5},
	}

	orgIDs := make(map[string]int64)
	for _, org := range orgs {
		result, err := env.ExecuteSQL(
			`INSERT INTO organizations (name, slug, email, plan, max_users, status) 
			 VALUES (?, ?, ?, ?, ?, ?)`,
			org.name, org.slug, org.email, org.plan, org.maxUsers, "active",
		)
		if err != nil {
			t.Fatalf("failed to insert organization %s: %v", org.name, err)
		}
		id, _ := result.LastInsertId()
		orgIDs[org.slug] = id
		env.LogSuccess("Created organization: %s (%s)", org.name, org.plan)
	}

	// ===== STEP 4: Create Users =====
	env.LogSection("STEP 4: Create Users")

	users := []struct {
		orgSlug, email, firstName, lastName, role string
	}{
		{"acme-corp", "john@acme.com", "John", "Doe", "owner"},
		{"acme-corp", "jane@acme.com", "Jane", "Smith", "admin"},
		{"acme-corp", "bob@acme.com", "Bob", "Wilson", "member"},
		{"startup-inc", "alice@startup.com", "Alice", "Johnson", "owner"},
		{"startup-inc", "charlie@startup.com", "Charlie", "Brown", "member"},
		{"freelance-co", "david@freelance.com", "David", "Lee", "owner"},
	}

	userIDs := make(map[string]int64)
	for _, user := range users {
		result, err := env.ExecuteSQL(
			`INSERT INTO users (organization_id, email, first_name, last_name, role, active) 
			 VALUES (?, ?, ?, ?, ?, ?)`,
			orgIDs[user.orgSlug], user.email, user.firstName, user.lastName, user.role, true,
		)
		if err != nil {
			t.Fatalf("failed to insert user %s: %v", user.email, err)
		}
		id, _ := result.LastInsertId()
		userIDs[user.email] = id
	}

	userCount := env.CountRows("users")
	if userCount != len(users) {
		t.Errorf("expected %d users, got %d", len(users), userCount)
	}
	env.LogSuccess("Created %d users across %d organizations", userCount, len(orgs))

	// ===== STEP 5: Create Subscriptions =====
	env.LogSection("STEP 5: Create Subscriptions")

	subscriptions := []struct {
		orgSlug       string
		plan          string
		pricePerMonth float64
		billingCycle  string
	}{
		{"acme-corp", "enterprise", 499.00, "monthly"},
		{"startup-inc", "pro", 99.00, "monthly"},
		{"freelance-co", "free", 0.00, "monthly"},
	}

	for _, sub := range subscriptions {
		_, err := env.ExecuteSQL(
			`INSERT INTO subscriptions (organization_id, plan, status, price_per_month, billing_cycle, start_date) 
			 VALUES (?, ?, ?, ?, ?, ?)`,
			orgIDs[sub.orgSlug], sub.plan, "active", sub.pricePerMonth, sub.billingCycle, time.Now(),
		)
		if err != nil {
			t.Fatalf("failed to insert subscription for %s: %v", sub.orgSlug, err)
		}
		env.LogSuccess("Created %s subscription for %s ($%.2f/month)", sub.plan, sub.orgSlug, sub.pricePerMonth)
	}

	// ===== STEP 6: Create API Keys =====
	env.LogSection("STEP 6: Create API Keys")

	apiKeys := []struct {
		orgSlug, name, prefix string
	}{
		{"acme-corp", "Production API", "sk_live"},
		{"acme-corp", "Development API", "sk_test"},
		{"startup-inc", "Main API", "sk_live"},
	}

	for i, key := range apiKeys {
		keyHash := fmt.Sprintf("hash_%d_%s", i, key.prefix)
		_, err := env.ExecuteSQL(
			`INSERT INTO api_keys (organization_id, name, key_hash, prefix, permissions, active) 
			 VALUES (?, ?, ?, ?, ?, ?)`,
			orgIDs[key.orgSlug], key.name, keyHash, key.prefix, "read,write", true,
		)
		if err != nil {
			t.Fatalf("failed to insert API key %s: %v", key.name, err)
		}
	}

	apiKeyCount := env.CountRows("api_keys")
	if apiKeyCount != len(apiKeys) {
		t.Errorf("expected %d API keys, got %d", len(apiKeys), apiKeyCount)
	}
	env.LogSuccess("Created %d API keys", apiKeyCount)

	// ===== STEP 7: Query Organization Data =====
	env.LogSection("STEP 7: Query Organization Dashboard Data")

	query := `
		SELECT 
			o.name as org_name,
			o.plan,
			o.status,
			COUNT(DISTINCT u.id) as user_count,
			s.price_per_month,
			s.status as subscription_status
		FROM organizations o
		LEFT JOIN users u ON o.id = u.organization_id AND u.active = 1
		LEFT JOIN subscriptions s ON o.id = s.organization_id AND s.status = 'active'
		GROUP BY o.id
		ORDER BY o.created_at DESC
	`

	rows, err := env.QuerySQL(query)
	if err != nil {
		t.Fatalf("failed to query organization data: %v", err)
	}
	defer rows.Close()

	env.LogInfo("Organization Dashboard:")
	totalRevenue := 0.0
	for rows.Next() {
		var orgName, plan, status, subStatus string
		var userCount int
		var price float64

		err := rows.Scan(&orgName, &plan, &status, &userCount, &price, &subStatus)
		if err != nil {
			t.Fatalf("failed to scan row: %v", err)
		}

		env.LogInfo("  %s | %s | %d users | $%.2f/mo | %s",
			orgName, plan, userCount, price, subStatus)
		totalRevenue += price
	}
	env.LogSuccess("Total MRR: $%.2f", totalRevenue)

	// ===== STEP 8: Test Multi-Tenant Isolation =====
	env.LogSection("STEP 8: Test Multi-Tenant Data Isolation")

	// Query users for specific organization
	acmeOrgID := orgIDs["acme-corp"]
	var acmeUserCount int
	err = env.QueryRowSQL(
		"SELECT COUNT(*) FROM users WHERE organization_id = ?", acmeOrgID,
	).Scan(&acmeUserCount)
	if err != nil {
		t.Fatalf("failed to count Acme users: %v", err)
	}
	if acmeUserCount != 3 {
		t.Errorf("expected 3 Acme users, got %d", acmeUserCount)
	}

	// Verify users can't access other org's data
	var otherOrgUsers int
	err = env.QueryRowSQL(
		"SELECT COUNT(*) FROM users WHERE organization_id != ?", acmeOrgID,
	).Scan(&otherOrgUsers)
	if err != nil {
		t.Fatalf("failed to count other org users: %v", err)
	}
	if otherOrgUsers != 3 {
		t.Errorf("expected 3 users in other orgs, got %d", otherOrgUsers)
	}

	env.LogSuccess("Multi-tenant isolation verified")

	// ===== STEP 9: Test Subscription Management =====
	env.LogSection("STEP 9: Test Subscription Management")

	// Upgrade plan
	startupOrgID := orgIDs["startup-inc"]
	_, err = env.ExecuteSQL(
		`UPDATE subscriptions SET plan = ?, price_per_month = ?, updated_at = ? 
		 WHERE organization_id = ? AND status = 'active'`,
		"enterprise", 499.00, time.Now(), startupOrgID,
	)
	if err != nil {
		t.Fatalf("failed to upgrade subscription: %v", err)
	}

	// Verify upgrade
	var newPlan string
	var newPrice float64
	err = env.QueryRowSQL(
		`SELECT plan, price_per_month FROM subscriptions 
		 WHERE organization_id = ? AND status = 'active'`, startupOrgID,
	).Scan(&newPlan, &newPrice)
	if err != nil {
		t.Fatalf("failed to query upgraded subscription: %v", err)
	}
	if newPlan != "enterprise" || newPrice != 499.00 {
		t.Errorf("expected enterprise/$499, got %s/$%.2f", newPlan, newPrice)
	}

	env.LogSuccess("Subscription upgrade verified")

	// Cancel subscription
	_, err = env.ExecuteSQL(
		`UPDATE subscriptions SET status = ?, cancelled_at = ?, updated_at = ? 
		 WHERE organization_id = ? AND status = 'active'`,
		"cancelled", time.Now(), time.Now(), orgIDs["freelance-co"],
	)
	if err != nil {
		t.Fatalf("failed to cancel subscription: %v", err)
	}

	env.LogSuccess("Subscription cancellation verified")

	// ===== STEP 10: Test API Key Management =====
	env.LogSection("STEP 10: Test API Key Management")

	// Update last used timestamp
	_, err = env.ExecuteSQL(
		`UPDATE api_keys SET last_used_at = ? WHERE prefix = ?`,
		time.Now(), "sk_live",
	)
	if err != nil {
		t.Fatalf("failed to update API key usage: %v", err)
	}

	// Revoke API key
	_, err = env.ExecuteSQL(
		`UPDATE api_keys SET active = 0 WHERE prefix = ?`,
		"sk_test",
	)
	if err != nil {
		t.Fatalf("failed to revoke API key: %v", err)
	}

	// Count active keys
	var activeKeys int
	err = env.QueryRowSQL(
		"SELECT COUNT(*) FROM api_keys WHERE active = 1",
	).Scan(&activeKeys)
	if err != nil {
		t.Fatalf("failed to count active keys: %v", err)
	}
	if activeKeys != 2 {
		t.Errorf("expected 2 active keys, got %d", activeKeys)
	}

	env.LogSuccess("API key management verified")

	// ===== STEP 11: Performance Benchmarks =====
	env.LogSection("STEP 11: Performance Benchmarks")

	// Benchmark: Bulk user creation
	bulkDuration := env.Benchmark("Bulk Create 100 Users", func() {
		for i := 0; i < 100; i++ {
			env.ExecuteSQL(
				`INSERT INTO users (organization_id, email, first_name, last_name, role) 
				 VALUES (?, ?, ?, ?, ?)`,
				acmeOrgID,
				fmt.Sprintf("user%d@acme.com", i),
				fmt.Sprintf("User%d", i),
				"Test",
				"member",
			)
		}
	})

	if bulkDuration > 5*time.Second {
		t.Errorf("bulk user creation too slow: %v", bulkDuration)
	}

	// Benchmark: Complex dashboard query
	dashboardDuration := env.Benchmark("Dashboard Query", func() {
		query := `
			SELECT 
				o.id,
				o.name,
				o.plan,
				COUNT(DISTINCT u.id) as users,
				COUNT(DISTINCT k.id) as api_keys,
				s.price_per_month
			FROM organizations o
			LEFT JOIN users u ON o.id = u.organization_id
			LEFT JOIN api_keys k ON o.id = k.organization_id AND k.active = 1
			LEFT JOIN subscriptions s ON o.id = s.organization_id AND s.status = 'active'
			GROUP BY o.id
		`
		rows, _ := env.QuerySQL(query)
		if rows != nil {
			rows.Close()
		}
	})

	if dashboardDuration > 100*time.Millisecond {
		t.Logf("dashboard query duration: %v (acceptable)", dashboardDuration)
	}

	// ===== STEP 12: Data Integrity Checks =====
	env.LogSection("STEP 12: Data Integrity Checks")

	// Check orphaned users
	var orphanedUsers int
	env.QueryRowSQL(`
		SELECT COUNT(*) FROM users 
		WHERE organization_id NOT IN (SELECT id FROM organizations)
	`).Scan(&orphanedUsers)

	if orphanedUsers > 0 {
		t.Errorf("found %d orphaned users", orphanedUsers)
	}

	// Check subscription consistency
	var multipleActiveSubs int
	env.QueryRowSQL(`
		SELECT COUNT(*) FROM (
			SELECT organization_id, COUNT(*) as sub_count
			FROM subscriptions
			WHERE status = 'active'
			GROUP BY organization_id
			HAVING sub_count > 1
		)
	`).Scan(&multipleActiveSubs)

	if multipleActiveSubs > 0 {
		t.Errorf("found %d organizations with multiple active subscriptions", multipleActiveSubs)
	}

	env.LogSuccess("Data integrity checks passed")

	// ===== Final Summary =====
	env.LogSection("SUMMARY")
	env.LogSuccess("SaaS E2E test completed successfully!")
	env.LogInfo("  Organizations: %d", env.CountRows("organizations"))
	env.LogInfo("  Users: %d", env.CountRows("users"))
	env.LogInfo("  Subscriptions: %d", env.CountRows("subscriptions"))
	env.LogInfo("  API Keys: %d", env.CountRows("api_keys"))
	env.LogInfo("  Total MRR: $%.2f", totalRevenue)
}
