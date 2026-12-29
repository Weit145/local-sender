package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/Weit145/local-sender/internal/domain"
	trmsql "github.com/avito-tech/go-transaction-manager/drivers/sql/v2"
	_ "modernc.org/sqlite"
)

var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS devices (
		id TEXT NOT NULL PRIMARY KEY,
		address TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS messages (
		id TEXT NOT NULL PRIMARY KEY,
		device_id TEXT NOT NULL,
		outgoing BOOLEAN NOT NULL DEFAULT FALSE,
		msg TEXT NOT NULL,
		create_at DATETIME NOT NULL,
		CONSTRAINT fk_device_id
			FOREIGN KEY (device_id) REFERENCES devices(id)
			ON DELETE CASCADE
			ON UPDATE RESTRICT
	)`,
	`CREATE INDEX IF NOT EXISTS messages_device_history_idx
		ON messages (device_id, create_at, id)`,
}

func ensureSchema(ctx context.Context, db *sql.DB) error {
	for _, stmt := range schemaStatements {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("apply schema: %w", err)
		}
	}
	return nil
}

const sqlitePragmas = "_busy_timeout=5000&_journal_mode=WAL&_synchronous=NORMAL"

func dataSourceName(addr string) string {
	separator := "?"
	if strings.Contains(addr, "?") {
		separator = "&"
	}
	return addr + separator + sqlitePragmas
}

type Repository struct {
	db        *sql.DB
	ctxGetter *trmsql.CtxGetter
}

func NewRepository(ctx context.Context, addr string) (*Repository, error) {
	if strings.TrimSpace(addr) == "" {
		return nil, domain.ErrValidation
	}

	db, err := sql.Open("sqlite", dataSourceName(addr))
	if err != nil {
		return nil, domain.ErrDatabase
	}

	db.SetMaxOpenConns(1)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, domain.ErrDatabase
	}

	if err := ensureSchema(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("%w: %w", domain.ErrDatabase, err)
	}

	return &Repository{
		db:        db,
		ctxGetter: trmsql.DefaultCtxGetter,
	}, nil
}

// Close closes the underlying database connection.
func (r *Repository) Close() error { return r.db.Close() }
