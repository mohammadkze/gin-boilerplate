package migrations

import (
	"fmt"
	"sort"
	"time"

	"github.com/jmoiron/sqlx"
)

type Migration struct {
	ID        int64
	Name      string
	Up        string
	Down      string
	AppliedAt *time.Time
}

type Migrator struct {
	db         *sqlx.DB
	migrations []Migration
}

func NewMigrator(db *sqlx.DB) *Migrator {
	return &Migrator{
		db:         db,
		migrations: make([]Migration, 0),
	}
}

func (m *Migrator) Register(migrations ...Migration) {
	m.migrations = append(m.migrations, migrations...)
	sort.Slice(m.migrations, func(i, j int) bool {
		return m.migrations[i].ID < m.migrations[j].ID
	})
}

func (m *Migrator) Init() error {
	query := `CREATE TABLE IF NOT EXISTS schema_migrations (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL UNIQUE,
		applied_at TIMESTAMP DEFAULT NOW()
	)`
	_, err := m.db.Exec(query)
	return err
}

func (m *Migrator) Up() error {
	if err := m.Init(); err != nil {
		return err
	}

	applied, err := m.getApplied()
	if err != nil {
		return err
	}

	for _, migration := range m.migrations {
		if applied[migration.Name] {
			continue
		}

		fmt.Printf("Applying migration: %s\n", migration.Name)
		tx, err := m.db.Beginx()
		if err != nil {
			return err
		}

		if _, err := tx.Exec(migration.Up); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %s failed: %w", migration.Name, err)
		}

		if _, err := tx.Exec("INSERT INTO schema_migrations(name) VALUES($1)", migration.Name); err != nil {
			tx.Rollback()
			return err
		}

		if err := tx.Commit(); err != nil {
			return err
		}

		fmt.Printf("Applied migration: %s\n", migration.Name)
	}

	return nil
}

func (m *Migrator) Down() error {
	applied, err := m.getApplied()
	if err != nil {
		return err
	}

	for i := len(m.migrations) - 1; i >= 0; i-- {
		migration := m.migrations[i]
		if !applied[migration.Name] {
			continue
		}

		fmt.Printf("Rolling back migration: %s\n", migration.Name)
		tx, err := m.db.Beginx()
		if err != nil {
			return err
		}

		if _, err := tx.Exec(migration.Down); err != nil {
			tx.Rollback()
			return fmt.Errorf("rollback %s failed: %w", migration.Name, err)
		}

		if _, err := tx.Exec("DELETE FROM schema_migrations WHERE name=$1", migration.Name); err != nil {
			tx.Rollback()
			return err
		}

		if err := tx.Commit(); err != nil {
			return err
		}

		fmt.Printf("Rolled back migration: %s\n", migration.Name)
	}

	return nil
}

func (m *Migrator) getApplied() (map[string]bool, error) {
	applied := make(map[string]bool)

	var names []string
	err := m.db.Select(&names, "SELECT name FROM schema_migrations")
	if err != nil {
		return nil, err
	}

	for _, name := range names {
		applied[name] = true
	}

	return applied, nil
}

func (m *Migrator) Status() error {
	applied, err := m.getApplied()
	if err != nil {
		return err
	}

	fmt.Println("\nMigration Status:")
	fmt.Println("=================")

	for _, migration := range m.migrations {
		status := "PENDING"
		if applied[migration.Name] {
			status = "APPLIED"
		}
		fmt.Printf("[%s] %s\n", status, migration.Name)
	}

	fmt.Println()
	return nil
}
