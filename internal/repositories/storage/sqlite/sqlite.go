package sqlite

import (
	"context"
	"database/sql"
	"strings"

	"github.com/Weit145/local-sender/internal/domain"
	trmsql "github.com/avito-tech/go-transaction-manager/drivers/sql/v2"
)

type Repository struct {
	db        *sql.DB
	ctxGetter *trmsql.CtxGetter
}

func NewRepository(ctx context.Context, addr string) (*Repository, error) {
	if strings.TrimSpace(addr) == "" {
		return nil, domain.ErrValidation
	}

	db, err := sql.Open("sqlite", addr)
	if err != nil {
		return nil, domain.ErrDatabase
	}

	db.SetMaxOpenConns(1)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, domain.ErrDatabase
	}

	return &Repository{
		db:        db,
		ctxGetter: trmsql.DefaultCtxGetter,
	}, nil
}
