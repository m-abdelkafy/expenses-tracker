package database

import (
	"os"
	"path/filepath"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func New(dbPath string) (*sqlx.DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	db, err := sqlx.Connect("sqlite", dbPath+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}

	// Set connection pool settings
	db.SetMaxOpenConns(1) // SQLite doesn't handle concurrent writes well
	db.SetMaxIdleConns(1)

	return db, nil
}

func Migrate(db *sqlx.DB) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			color TEXT DEFAULT '#6B7280',
			icon TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS import_batches (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			filename TEXT NOT NULL,
			records_imported INTEGER DEFAULT 0,
			records_skipped INTEGER DEFAULT 0,
			imported_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS expenses (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			date DATE NOT NULL,
			description TEXT NOT NULL,
			amount REAL NOT NULL,
			category_id INTEGER NOT NULL,
			import_batch_id INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (category_id) REFERENCES categories(id),
			FOREIGN KEY (import_batch_id) REFERENCES import_batches(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_expenses_date ON expenses(date)`,
		`CREATE INDEX IF NOT EXISTS idx_expenses_category ON expenses(category_id)`,
		`CREATE INDEX IF NOT EXISTS idx_expenses_date_category ON expenses(date, category_id)`,
		`CREATE TABLE IF NOT EXISTS budgets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			category_id INTEGER NOT NULL,
			amount REAL NOT NULL,
			period_type TEXT NOT NULL CHECK(period_type IN ('monthly', 'weekly')),
			is_active INTEGER DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (category_id) REFERENCES categories(id),
			UNIQUE(category_id, period_type)
		)`,
	}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return err
		}
	}

	// Seed default categories if none exist
	var count int
	if err := db.Get(&count, "SELECT COUNT(*) FROM categories"); err != nil {
		return err
	}

	if count == 0 {
		defaultCategories := []struct {
			Name  string
			Color string
		}{
			{"Food & Dining", "#EF4444"},
			{"Transportation", "#F59E0B"},
			{"Shopping", "#10B981"},
			{"Entertainment", "#3B82F6"},
			{"Bills & Utilities", "#8B5CF6"},
			{"Healthcare", "#EC4899"},
			{"Travel", "#06B6D4"},
			{"Other", "#6B7280"},
		}

		for _, cat := range defaultCategories {
			_, err := db.Exec("INSERT INTO categories (name, color) VALUES (?, ?)", cat.Name, cat.Color)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
