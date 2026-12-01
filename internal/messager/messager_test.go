package messager

import (
	"context"
	"testing"
	"testing/synctest"

	"github.com/Weit145/local-sender/internal/connect"
)

func TestWatchConnectCancellationWithFullEvents(t *testing.T) {
	for _, terminal := range []bool{false, true} {
		name := "message"
		if terminal {
			name = "termination"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				m := NewMessager(stubConnect{})
				for range cap(m.hub.out) {
					m.hub.out <- Event{}
				}
				conn := connect.NewConnection("peer:1234")
				id, _ := m.addConnect(conn)
				stopped := make(chan struct{})
				go func() {
					m.watchConnect(ctx, id, nil)
					close(stopped)
				}()
				if terminal {
					close(conn.Done)
				} else {
					conn.Recv <- []byte("pending")
				}
				synctest.Wait()
				select {
				case <-stopped:
					t.Fatal("publication must wait while the event buffer is full")
				default:
				}
				cancel()
				synctest.Wait()
				select {
				case <-stopped:
				default:
					t.Fatal("watcher blocked after cancellation")
				}
				if m.getConnect(id) != nil {
					t.Fatal("canceled connection remains registered")
				}
				if !terminal {
					select {
					case <-conn.Exit:
					default:
						t.Fatal("cancellation did not close the connection")
					}
				}
			})
		})
	}
}

func TestNewConnectServerCancellationWithFullEvents(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		conn := connect.NewConnection("peer:4321")
		m := NewMessager(stubConnect{
			server: func(_ context.Context, incoming chan *connect.Connection, _ chan error) {
				incoming <- conn
			},
		})
		for range cap(m.hub.out) {
			m.hub.out <- Event{}
		}
		m.NewConnectServer(ctx)
		synctest.Wait()
		if len(m.connects) != 1 {
			t.Fatal("incoming connection was not registered before publication")
		}
		cancel()
		synctest.Wait()
		if len(m.connects) != 0 || len(m.addrs) != 0 {
			t.Fatal("canceled request remains registered")
		}
		select {
		case <-conn.Exit:
		default:
			t.Fatal("canceled incoming connection was not closed")
		}
	})
}
