package service

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

var (
	testSchemaOnce sync.Once
	testSchemaErr  error
)

// openTestDB connects to the dedicated test database named by TEST_DB_DSN,
// prepares the schema once, and deletes all rows before and after each test.
//
// Example:
//
//	$env:TEST_DB_DSN = 'user:pass@tcp(127.0.0.1:3306)/campus_apply_tracker_test?parseTime=true&loc=UTC&charset=utf8mb4'
//	go test ./...
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := strings.TrimSpace(os.Getenv("TEST_DB_DSN"))
	if dsn == "" {
		t.Skip("TEST_DB_DSN is not set; skipping MySQL integration tests")
	}

	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("parse TEST_DB_DSN: %v", err)
	}
	if cfg.DBName == "" || !strings.HasSuffix(cfg.DBName, "_test") {
		t.Fatalf("TEST_DB_DSN must point to a database whose name ends in _test (got %q)", cfg.DBName)
	}

	// Keep time handling the same as the application's DSN. MultiStatements
	// is needed to execute the migration file in one Exec.
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.MultiStatements = true

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	testSchemaOnce.Do(func() { testSchemaErr = resetTestSchema(db) })
	if testSchemaErr != nil {
		t.Fatalf("prepare test schema: %v", testSchemaErr)
	}

	if err := clearTestTables(db); err != nil {
		t.Fatalf("clear test tables before test: %v", err)
	}
	t.Cleanup(func() {
		if err := clearTestTables(db); err != nil {
			t.Errorf("clear test tables after test: %v", err)
		}
	})

	return db
}

func resetTestSchema(db *sql.DB) error {
	dropOrder := []string{
		"event_reschedules",
		"application_events",
		"applications",
		"users",
	}
	for _, table := range dropOrder {
		if _, err := db.Exec("DROP TABLE IF EXISTS " + table); err != nil {
			return fmt.Errorf("drop %s: %w", table, err)
		}
	}

	migrationPath := filepath.Join("..", "..", "migrations", "0001_init.up.sql")
	migration, err := os.ReadFile(migrationPath)
	if err != nil {
		return fmt.Errorf("read migration: %w", err)
	}
	if _, err := db.Exec(string(migration)); err != nil {
		return fmt.Errorf("apply migration: %w", err)
	}
	return nil
}

func clearTestTables(db *sql.DB) error {
	deleteOrder := []string{
		"event_reschedules",
		"application_events",
		"applications",
		"users",
	}
	for _, table := range deleteOrder {
		if _, err := db.Exec("DELETE FROM " + table); err != nil {
			return fmt.Errorf("delete from %s: %w", table, err)
		}
	}
	return nil
}

func seedUser(t *testing.T, db *sql.DB, username string) int64 {
	t.Helper()

	res, err := db.Exec(
		`INSERT INTO users (username, password_hash, role) VALUES (?, ?, 'user')`,
		username, "test-only-hash",
	)
	if err != nil {
		t.Fatalf("seed user %q: %v", username, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("seed user %q: last insert id: %v", username, err)
	}
	return id
}

func seedApplication(t *testing.T, db *sql.DB, userID int64, appliedOn, outcome *string) int64 {
	t.Helper()

	now := time.Now().UTC()
	res, err := db.Exec(`
		INSERT INTO applications
			(user_id, company, job_title, channel, resume_version,
			 applied_on, deadline_on, outcome, created_at, updated_at)
		VALUES (?, 'Test Co', 'Backend', '', '', ?, NULL, ?, ?, ?)`,
		userID, appliedOn, outcome, now, now,
	)
	if err != nil {
		t.Fatalf("seed application: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("seed application: last insert id: %v", err)
	}
	return id
}

func countEvents(t *testing.T, db *sql.DB) int {
	t.Helper()

	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM application_events`).Scan(&n); err != nil {
		t.Fatalf("count events: %v", err)
	}
	return n
}
