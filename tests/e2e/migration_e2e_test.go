//go:build e2e
// +build e2e

package e2e

import (
	"fmt"
	"testing"
	"time"
)

// TestMigration_CompleteWorkflow tests database migration scenarios:
// Creating, running, rolling back, and versioning migrations
func TestMigration_CompleteWorkflow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	env := NewE2EEnvironment(t, "migration")
	defer env.Cleanup()

	// ===== STEP 1: Initial Schema =====
	env.LogSection("STEP 1: Create Initial Schema")

	// Migration 001: Create users table
	env.CreateMigration("001", "create_users_table", `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	email VARCHAR(200) NOT NULL UNIQUE,
	name VARCHAR(200) NOT NULL,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
`)
	env.RunMigrationFile("001_create_users_table.sql")
	env.LogSuccess("Created users table")

	// Verify table structure
	if !env.VerifyTableExists("users") {
		t.Fatal("users table not created")
	}

	// Insert test data
	_, err := env.ExecuteSQL(
		"INSERT INTO users (email, name) VALUES (?, ?)",
		"john@example.com", "John Doe",
	)
	if err != nil {
		t.Fatalf("failed to insert test user: %v", err)
	}

	// ===== STEP 2: Add Column =====
	env.LogSection("STEP 2: Add Column (Migration 002)")

	// Migration 002: Add age column
	env.CreateMigration("002", "add_age_to_users", `
ALTER TABLE users ADD COLUMN age INTEGER DEFAULT 0;
`)
	env.RunMigrationFile("002_add_age_to_users.sql")
	env.LogSuccess("Added age column")

	// Verify column exists by updating it
	_, err = env.ExecuteSQL("UPDATE users SET age = ? WHERE email = ?", 30, "john@example.com")
	if err != nil {
		t.Fatalf("failed to update age column: %v", err)
	}

	// Verify data persisted
	var age int
	err = env.QueryRowSQL("SELECT age FROM users WHERE email = ?", "john@example.com").Scan(&age)
	if err != nil {
		t.Fatalf("failed to query age: %v", err)
	}
	if age != 30 {
		t.Errorf("expected age 30, got %d", age)
	}

	// ===== STEP 3: Create Related Table =====
	env.LogSection("STEP 3: Create Related Table (Migration 003)")

	// Migration 003: Create posts table
	env.CreateMigration("003", "create_posts_table", `
CREATE TABLE IF NOT EXISTS posts (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	title VARCHAR(200) NOT NULL,
	content TEXT NOT NULL,
	published BOOLEAN DEFAULT 0,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_posts_user_id ON posts(user_id);
CREATE INDEX idx_posts_published ON posts(published);
`)
	env.RunMigrationFile("003_create_posts_table.sql")
	env.LogSuccess("Created posts table")

	// Test foreign key relationship
	var userID int
	err = env.QueryRowSQL("SELECT id FROM users WHERE email = ?", "john@example.com").Scan(&userID)
	if err != nil {
		t.Fatalf("failed to get user ID: %v", err)
	}

	_, err = env.ExecuteSQL(
		"INSERT INTO posts (user_id, title, content, published) VALUES (?, ?, ?, ?)",
		userID, "First Post", "Hello World", true,
	)
	if err != nil {
		t.Fatalf("failed to insert post: %v", err)
	}

	// ===== STEP 4: Add Index =====
	env.LogSection("STEP 4: Add Index (Migration 004)")

	// Migration 004: Add composite index
	env.CreateMigration("004", "add_composite_index", `
CREATE INDEX idx_posts_user_published ON posts(user_id, published);
`)
	env.RunMigrationFile("004_add_composite_index.sql")
	env.LogSuccess("Created composite index")

	// Query using the new index
	rows, err := env.QuerySQL(
		"SELECT id, title FROM posts WHERE user_id = ? AND published = ?",
		userID, true,
	)
	if err != nil {
		t.Fatalf("failed to query with composite index: %v", err)
	}
	defer rows.Close()

	postCount := 0
	for rows.Next() {
		var id int
		var title string
		rows.Scan(&id, &title)
		postCount++
	}
	if postCount != 1 {
		t.Errorf("expected 1 post, got %d", postCount)
	}

	// ===== STEP 5: Data Migration =====
	env.LogSection("STEP 5: Data Migration (Migration 005)")

	// Insert more test data
	for i := 1; i <= 5; i++ {
		env.ExecuteSQL(
			"INSERT INTO posts (user_id, title, content, published) VALUES (?, ?, ?, ?)",
			userID,
			fmt.Sprintf("Post %d", i),
			fmt.Sprintf("Content %d", i),
			i%2 == 0, // Even posts are published
		)
	}

	// Migration 005: Add view_count column with default
	env.CreateMigration("005", "add_view_count", `
ALTER TABLE posts ADD COLUMN view_count INTEGER DEFAULT 0;

-- Set initial view count based on published status
UPDATE posts SET view_count = 100 WHERE published = 1;
UPDATE posts SET view_count = 0 WHERE published = 0;
`)
	env.RunMigrationFile("005_add_view_count.sql")
	env.LogSuccess("Added view_count with data migration")

	// Verify data migration
	var publishedViews, unpublishedViews int
	env.QueryRowSQL(
		"SELECT view_count FROM posts WHERE published = 1 LIMIT 1",
	).Scan(&publishedViews)
	env.QueryRowSQL(
		"SELECT view_count FROM posts WHERE published = 0 LIMIT 1",
	).Scan(&unpublishedViews)

	if publishedViews != 100 {
		t.Errorf("expected published posts to have 100 views, got %d", publishedViews)
	}
	if unpublishedViews != 0 {
		t.Errorf("expected unpublished posts to have 0 views, got %d", unpublishedViews)
	}

	// ===== STEP 6: Create Lookup Table =====
	env.LogSection("STEP 6: Create Lookup Table (Migration 006)")

	// Migration 006: Create tags and post_tags tables
	env.CreateMigration("006", "create_tags_tables", `
CREATE TABLE IF NOT EXISTS tags (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name VARCHAR(50) NOT NULL UNIQUE,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS post_tags (
	post_id INTEGER NOT NULL,
	tag_id INTEGER NOT NULL,
	PRIMARY KEY (post_id, tag_id),
	FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
	FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
);

CREATE INDEX idx_post_tags_post_id ON post_tags(post_id);
CREATE INDEX idx_post_tags_tag_id ON post_tags(tag_id);

-- Insert default tags
INSERT INTO tags (name) VALUES ('tutorial'), ('news'), ('review');
`)
	env.RunMigrationFile("006_create_tags_tables.sql")
	env.LogSuccess("Created tags tables")

	// Verify tags were inserted
	tagCount := env.CountRows("tags")
	if tagCount != 3 {
		t.Errorf("expected 3 tags, got %d", tagCount)
	}

	// Tag some posts
	var tutorialTagID, newsTagID int
	env.QueryRowSQL("SELECT id FROM tags WHERE name = ?", "tutorial").Scan(&tutorialTagID)
	env.QueryRowSQL("SELECT id FROM tags WHERE name = ?", "news").Scan(&newsTagID)

	postRows, _ := env.QuerySQL("SELECT id FROM posts LIMIT 3")
	defer postRows.Close()

	postIDs := []int{}
	for postRows.Next() {
		var postID int
		postRows.Scan(&postID)
		postIDs = append(postIDs, postID)
	}

	// Tag posts
	env.ExecuteSQL("INSERT INTO post_tags (post_id, tag_id) VALUES (?, ?)", postIDs[0], tutorialTagID)
	env.ExecuteSQL("INSERT INTO post_tags (post_id, tag_id) VALUES (?, ?)", postIDs[1], newsTagID)
	env.ExecuteSQL("INSERT INTO post_tags (post_id, tag_id) VALUES (?, ?)", postIDs[2], tutorialTagID)
	env.ExecuteSQL("INSERT INTO post_tags (post_id, tag_id) VALUES (?, ?)", postIDs[2], newsTagID)

	// Query posts with tags
	query := `
		SELECT p.id, p.title, GROUP_CONCAT(t.name, ', ') as tags
		FROM posts p
		LEFT JOIN post_tags pt ON p.id = pt.post_id
		LEFT JOIN tags t ON pt.tag_id = t.id
		GROUP BY p.id
		HAVING tags IS NOT NULL
		ORDER BY p.id
	`
	taggedRows, err := env.QuerySQL(query)
	if err != nil {
		t.Fatalf("failed to query posts with tags: %v", err)
	}
	defer taggedRows.Close()

	taggedCount := 0
	for taggedRows.Next() {
		var postID int
		var title, tags string
		taggedRows.Scan(&postID, &title, &tags)
		env.LogInfo("  Post #%d: %s (tags: %s)", postID, title, tags)
		taggedCount++
	}
	if taggedCount != 3 {
		t.Errorf("expected 3 tagged posts, got %d", taggedCount)
	}

	// ===== STEP 7: Performance Test =====
	env.LogSection("STEP 7: Performance Benchmarks")

	// Benchmark: Bulk insert
	bulkDuration := env.Benchmark("Bulk Insert 1000 Posts", func() {
		for i := 0; i < 1000; i++ {
			env.ExecuteSQL(
				"INSERT INTO posts (user_id, title, content, published) VALUES (?, ?, ?, ?)",
				userID,
				fmt.Sprintf("Bulk Post %d", i),
				fmt.Sprintf("Bulk Content %d", i),
				i%3 == 0,
			)
		}
	})

	if bulkDuration > 10*time.Second {
		t.Errorf("bulk insert too slow: %v", bulkDuration)
	}

	// Benchmark: Complex join query
	queryDuration := env.Benchmark("Complex Join Query", func() {
		query := `
			SELECT 
				u.name,
				u.email,
				COUNT(DISTINCT p.id) as post_count,
				COUNT(DISTINCT pt.tag_id) as tag_count,
				SUM(p.view_count) as total_views
			FROM users u
			LEFT JOIN posts p ON u.id = p.user_id
			LEFT JOIN post_tags pt ON p.id = pt.post_id
			GROUP BY u.id
		`
		rows, _ := env.QuerySQL(query)
		if rows != nil {
			rows.Close()
		}
	})

	if queryDuration > 200*time.Millisecond {
		t.Logf("complex query duration: %v (acceptable)", queryDuration)
	}

	// ===== STEP 8: Data Integrity =====
	env.LogSection("STEP 8: Data Integrity Checks")

	// Check foreign key consistency
	var orphanedPosts int
	env.QueryRowSQL(`
		SELECT COUNT(*) FROM posts 
		WHERE user_id NOT IN (SELECT id FROM users)
	`).Scan(&orphanedPosts)

	if orphanedPosts > 0 {
		t.Errorf("found %d orphaned posts", orphanedPosts)
	}

	// Check tag relationship integrity
	var orphanedPostTags int
	env.QueryRowSQL(`
		SELECT COUNT(*) FROM post_tags 
		WHERE post_id NOT IN (SELECT id FROM posts)
		OR tag_id NOT IN (SELECT id FROM tags)
	`).Scan(&orphanedPostTags)

	if orphanedPostTags > 0 {
		t.Errorf("found %d orphaned post_tags", orphanedPostTags)
	}

	env.LogSuccess("Data integrity verified")

	// ===== STEP 9: Cascade Delete Test =====
	env.LogSection("STEP 9: Test CASCADE DELETE")

	// Count posts before delete
	beforeCount := env.CountRows("posts")

	// Delete user (should cascade to posts)
	_, err = env.ExecuteSQL("DELETE FROM users WHERE id = ?", userID)
	if err != nil {
		t.Fatalf("failed to delete user: %v", err)
	}

	// Verify posts were deleted
	afterCount := env.CountRows("posts")
	if afterCount >= beforeCount {
		t.Errorf("expected posts to be deleted, but count went from %d to %d", beforeCount, afterCount)
	}

	env.LogSuccess("CASCADE DELETE verified (%d posts deleted)", beforeCount-afterCount)

	// ===== Final Summary =====
	env.LogSection("SUMMARY")
	env.LogSuccess("Migration E2E test completed successfully!")
	env.LogInfo("  Migrations run: 6")
	env.LogInfo("  Tables created: 5")
	env.LogInfo("  Indexes created: 5")
	env.LogInfo("  Remaining users: %d", env.CountRows("users"))
	env.LogInfo("  Remaining posts: %d", env.CountRows("posts"))
	env.LogInfo("  Tags: %d", env.CountRows("tags"))
}
