package messaging

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Weit145/local-sender/internal/domain"
	"github.com/Weit145/local-sender/internal/transport"
)

type serverStub struct {
	listen func(context.Context, chan *transport.Connection, chan error, chan struct{})
}

func (s serverStub) ClientConnect(context.Context, string, *transport.Connection) error {
	return nil
}

func (s serverStub) ListenServer(
	ctx context.Context,
	incoming chan *transport.Connection,
	errCh chan error,
	ready chan struct{},
) {
	s.listen(ctx, incoming, errCh, ready)
}

func TestStopBeforeServerStart(t *testing.T) {
	t.Parallel()
	m := NewConnectManager(serverStub{})
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	for range 2 {
		if err := m.Stop(ctx); err != nil {
			t.Fatalf("Stop without server: %v", err)
		}
	}
	if err := m.StartServer(ctx); !errors.Is(err, domain.ErrManagerStopped) {
		t.Fatalf("StartServer after Stop = %v, want ErrManagerStopped", err)
	}
}

func TestConcurrentServerStart(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	m := NewConnectManager(serverStub{listen: func(
		ctx context.Context, _ chan *transport.Connection, errCh chan error, ready chan struct{},
	) {
		calls.Add(1)
		close(ready)
		<-ctx.Done()
		errCh <- ctx.Err()
	}})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	results := make(chan error, 12)
	for range cap(results) {
		go func() { results <- m.StartServer(ctx) }()
	}
	started := 0
	for range cap(results) {
		switch err := <-results; {
		case err == nil:
			started++
		case errors.Is(err, domain.ErrServerAlreadyStarted):
		default:
			t.Fatalf("StartServer: %v", err)
		}
	}
	if started != 1 || calls.Load() != 1 {
		t.Fatalf("successful starts = %d, listener calls = %d; want 1 each", started, calls.Load())
	}
	if err := m.Stop(ctx); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if err := m.StartServer(ctx); !errors.Is(err, domain.ErrManagerStopped) {
		t.Fatalf("StartServer after Stop = %v, want ErrManagerStopped", err)
	}
}

func TestFailedServerCannotRestart(t *testing.T) {
	t.Parallel()
	listenErr := errors.New("listen failed")
	m := NewConnectManager(serverStub{listen: func(
		_ context.Context, _ chan *transport.Connection, errCh chan error, _ chan struct{},
	) {
		errCh <- listenErr
	}})
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := m.StartServer(ctx); !errors.Is(err, listenErr) {
		t.Fatalf("StartServer = %v, want listen error", err)
	}
	if err := m.StartServer(ctx); !errors.Is(err, domain.ErrServerAlreadyStarted) {
		t.Fatalf("retry = %v, want ErrServerAlreadyStarted", err)
	}
	if err := m.Stop(ctx); err != nil {
		t.Fatalf("Stop after failed start: %v", err)
	}
}

func TestStopServerWaitCanBeCanceled(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	stopCtx, cancelStop := context.WithCancel(ctx)
	defer cancelStop()
	m := NewConnectManager(serverStub{listen: func(
		ctx context.Context, _ chan *transport.Connection, errCh chan error, ready chan struct{},
	) {
		close(ready)
		<-ctx.Done()
		cancelStop()
		<-release
		errCh <- ctx.Err()
	}})
	defer close(release)
	if err := m.StartServer(ctx); err != nil {
		t.Fatalf("StartServer: %v", err)
	}
	if err := m.Stop(stopCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Stop = %v, want context.Canceled", err)
	}
}

func TestCanceledStartDoesNotConsumeServerStart(t *testing.T) {
	t.Parallel()
	m := NewConnectManager(serverStub{})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := m.StartServer(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("StartServer = %v, want context.Canceled", err)
	}
	if err := m.Stop(t.Context()); err != nil {
		t.Fatalf("Stop after canceled start: %v", err)
	}
}
