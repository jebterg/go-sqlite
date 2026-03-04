package sqlite

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

// Open opens a SQLite database using the pure-Go modernc.org/sqlite driver.
//
// DSN examples:
//   - ":memory:"
//   - "file:test.db?_pragma=journal_mode(WAL)"
func Open(dsn string) (*sql.DB, error) {
	return sql.Open("sqlite", dsn)
}
