package messager

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/Weit145/local-sender/internal/connect"
)

type stubConnect struct {
	client func(context.Context, string, *connect.Connection) error
	server func(context.Context, chan *connect.Connection, chan error)
}

func (s stubConnect) ClientConnect(ctx context.Context, addr string, conn *connect.Connection) error {
	return s.client(ctx, addr, conn)
}

func (s stubConnect) ListenServer(ctx context.Context, incoming chan *connect.Connection, errCh chan error) {
	s.server(ctx, incoming, errCh)
}

func nextEvent(t *testing.T, m *Messager) Event {
	t.Helper()
	synctest.Wait()
	select {
	case event := <-m.Events():
		return event
	default:
		t.Fatal("expected an event")
		return Event{}
	}
}

func TestNewConnectClientSessionResult(t *testing.T) {
	for _, sessionErr := range []error{nil, errors.New("dial failed")} {
		name := "normal close"
		if sessionErr != nil {
			name = "immediate failure"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				m := NewMessager(stubConnect{
					client: func(_ context.Context, _ string, conn *connect.Connection) error {
						// The transport normally closes Done before returning.
						conn.Err = sessionErr
						close(conn.Done)
						return sessionErr
					},
				})
				id := m.NewConnectClient(context.Background(), "peer:1234")
				event := nextEvent(t, m)
				if event.Type != EventConnectionClosed || event.ID != id || event.Address != "peer:1234" {
					t.Fatalf("unexpected event: %+v", event)
				}
				if !errors.Is(event.Err, sessionErr) {
					t.Fatalf("error = %v, want %v", event.Err, sessionErr)
				}
				if m.getConnect(id) != nil {
					t.Fatal("closed connection remains registered")
				}
				if len(m.hub.out) != 0 {
					t.Fatal("duplicate termination event")
				}
			})
		})
	}
}

func TestNewConnectClientDuplicate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		calls := 0
		m := NewMessager(stubConnect{
			client: func(ctx context.Context, _ string, _ *connect.Connection) error {
				calls++
				<-ctx.Done()
				return ctx.Err()
			},
		})
		id := m.NewConnectClient(ctx, "peer:1234")
		other := m.NewConnectClient(ctx, "peer:1234")
		synctest.Wait()
		if id != other || calls != 1 {
			t.Fatalf("duplicate connection: IDs %v / %v, calls %d", id, other, calls)
		}
		cancel()
		synctest.Wait()
		if m.getConnect(id) != nil || len(m.hub.out) != 0 {
			t.Fatal("cancellation must clean registration without an error event")
		}
	})
}

func TestNewConnectServerIncoming(t *testing.T) {
	for _, approval := range []string{"ACCEPTED", "REJECTED"} {
		t.Run(approval, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				conn := connect.NewConnection("peer:4321")
				m := NewMessager(stubConnect{
					server: func(_ context.Context, incoming chan *connect.Connection, _ chan error) {
						incoming <- conn
					},
				})
				m.NewConnectServer(ctx)
				request := nextEvent(t, m)
				if request.Type != EventConnectionRequested || request.Address != conn.RemoteAddr {
					t.Fatalf("unexpected request: %+v", request)
				}
				if m.getConnect(request.ID) != conn {
					t.Fatal("request ID does not identify the registered connection")
				}
				gotApproval := make(chan string, 1)
				go func() { gotApproval <- string(<-conn.Send) }()
				var err error
				if approval == "ACCEPTED" {
					err = m.Accept(ctx, request.ID)
				} else {
					err = m.Reject(ctx, request.ID)
				}
				if err != nil {
					t.Fatal(err)
				}
				if got := <-gotApproval; got != approval {
					t.Fatalf("approval = %q, want %q", got, approval)
				}
				if approval == "ACCEPTED" {
					conn.Recv <- []byte("hello")
					message := nextEvent(t, m)
					if message.Type != EventMessageReceived || message.ID != request.ID ||
						message.Address != conn.RemoteAddr || message.Text != "hello" {
						t.Fatalf("unexpected message: %+v", message)
					}
				}
				sessionErr := errors.New("session ended")
				conn.Err = sessionErr
				close(conn.Done)
				closed := nextEvent(t, m)
				if closed.Type != EventConnectionClosed || closed.ID != request.ID ||
					closed.Address != conn.RemoteAddr || !errors.Is(closed.Err, sessionErr) {
					t.Fatalf("unexpected close: %+v", closed)
				}
				if m.getConnect(request.ID) != nil || len(m.hub.out) != 0 {
					t.Fatal("connection not removed or termination event duplicated")
				}
			})
		})
	}
}

func TestNewConnectServerError(t *testing.T) {
	for _, canceled := range []bool{false, true} {
		name := "listen failure"
		if canceled {
			name = "normal shutdown"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				listenErr := errors.New("address already in use")
				m := NewMessager(stubConnect{
					server: func(ctx context.Context, _ chan *connect.Connection, errCh chan error) {
						if canceled {
							<-ctx.Done()
							errCh <- ctx.Err()
							return
						}
						errCh <- listenErr
					},
				})
				m.NewConnectServer(ctx)
				if canceled {
					cancel()
					synctest.Wait()
					if len(m.hub.out) != 0 {
						t.Fatal("normal shutdown emitted an error")
					}
					return
				}
				event := nextEvent(t, m)
				if event.Type != EventServerError || !errors.Is(event.Err, listenErr) {
					t.Fatalf("unexpected error: %+v", event)
				}
			})
		})
	}
}
