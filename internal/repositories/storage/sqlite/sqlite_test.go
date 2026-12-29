package sqlite

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

func TestConcurrentRepositoriesSameDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "local-sender.db")

	first, err := NewRepository(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()

	second, err := NewRepository(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()

	device := domain.NewDevice(uuid.New(), "127.0.0.1:8080")
	if err := first.CreateNewDevice(ctx, device); err != nil {
		t.Fatal(err)
	}

	const perRepository = 20
	errs := make(chan error, 2*perRepository)
	var wg sync.WaitGroup
	for _, repo := range []*Repository{first, second} {
		for i := 0; i < perRepository; i++ {
			msg := domain.NewMessage(device, "message", true)
			wg.Add(1)
			go func(repo *Repository, msg domain.Message) {
				defer wg.Done()
				errs <- repo.CreateMessage(ctx, msg)
			}(repo, msg)
		}
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent insert: %v", err)
		}
	}
}
