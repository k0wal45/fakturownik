// Package db otwiera bazę SQLite i wykonuje migracje schematu.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// migrations to kolejne kroki schematu. NIGDY nie zmieniaj ani nie usuwaj
// istniejących wpisów: nowe zmiany dopisuj na końcu listy.
var migrations = []string{
	// 1: koszty i sesje
	`CREATE TABLE costs (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		date          TEXT    NOT NULL,
		description   TEXT    NOT NULL,
		category      TEXT    NOT NULL,
		amount_grosze INTEGER NOT NULL CHECK (amount_grosze > 0),
		created_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
	);
	CREATE INDEX idx_costs_date ON costs(date);
	CREATE TABLE sessions (
		token_hash TEXT    PRIMARY KEY,
		expires_at INTEGER NOT NULL
	);`,
}

// Open otwiera (lub tworzy) bazę pod path i doprowadza schemat do najnowszej wersji.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("tworzenie katalogu bazy: %w", err)
		}
	}
	dsn := "file:" + filepath.ToSlash(path) +
		"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)"
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// SQLite i tak zapisuje jednym wątkiem; jedno połączenie upraszcza sprawę.
	conn.SetMaxOpenConns(1)
	if err := conn.PingContext(ctx); err != nil {
		conn.Close()
		return nil, fmt.Errorf("otwieranie bazy %s: %w", path, err)
	}
	if err := migrate(ctx, conn); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

func migrate(ctx context.Context, conn *sql.DB) error {
	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
	)`); err != nil {
		return fmt.Errorf("tabela migracji: %w", err)
	}
	var current int
	if err := conn.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&current); err != nil {
		return err
	}
	if current > len(migrations) {
		return fmt.Errorf("baza ma wersję schematu %d, a program zna tylko %d: użyj nowszej wersji programu", current, len(migrations))
	}
	for v := current + 1; v <= len(migrations); v++ {
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, migrations[v-1]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migracja %d: %w", v, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations(version) VALUES (?)`, v); err != nil {
			tx.Rollback()
			return fmt.Errorf("migracja %d: %w", v, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("migracja %d: %w", v, err)
		}
	}
	return nil
}
