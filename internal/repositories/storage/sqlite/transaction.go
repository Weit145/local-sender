package sqlite

import (
	"context"
	"fmt"

	trmsql "github.com/avito-tech/go-transaction-manager/drivers/sql/v2"
	trmmanager "github.com/avito-tech/go-transaction-manager/trm/v2/manager"

	"github.com/Weit145/local-sender/internal/domain"
)

type TrManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

func NewTrManager(repo *Repository) (TrManager, error) {
	manager, err := trmmanager.New(trmsql.NewDefaultFactory(repo.db))
	if err != nil {
		return nil, fmt.Errorf("%w: create transaction manager: %w", domain.ErrDatabase, err)
	}

	return manager, nil
}
