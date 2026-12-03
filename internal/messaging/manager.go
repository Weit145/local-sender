package messaging

import (
	"context"
	"sync"
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
	"github.com/Weit145/local-sender/internal/transport"
)

type Connect interface {
	ClientConnect(context.Context, string, *transport.Connection) error
	ListenServer(context.Context, chan *transport.Connection, chan error, chan struct{})
}

type Lifecycle struct {
	Exit chan struct{}
	Done chan struct{}

	stopOnce      sync.Once
	serverStarted bool // Protected by ConnectManager.mx.
}

func (l *Lifecycle) Stop() {
	l.stopOnce.Do(func() {
		close(l.Exit)
	})
}

type ConnectManager struct {
	Lifecycle Lifecycle
	mx        sync.Mutex
	addrs     map[string]uuid.UUID
	connects  map[uuid.UUID]*transport.Connection
	con       Connect
	out       chan domain.Event
}

func NewConnectManager(con Connect) *ConnectManager {
	return &ConnectManager{
		con:      con,
		addrs:    make(map[string]uuid.UUID),
		connects: make(map[uuid.UUID]*transport.Connection),
		out:      make(chan domain.Event, 100),
		Lifecycle: Lifecycle{
			Exit: make(chan struct{}),
			Done: make(chan struct{}),
		},
	}
}
func (m *ConnectManager) closeStop() {
	m.Lifecycle.Stop()
}

func (m *ConnectManager) Events() <-chan domain.Event { return m.out }

func (m *ConnectManager) publish(ctx context.Context, event domain.Event) bool {
	if ctx.Err() != nil {
		return false
	}
	select {
	case m.out <- event:
		return true
	case <-ctx.Done():
		return false
	case <-m.Lifecycle.Done:
		return false
	case <-m.Lifecycle.Exit:
		return false
	}
}

func (m *ConnectManager) deleteConnect(id uuid.UUID) {
	m.mx.Lock()
	defer m.mx.Unlock()
	conect, ok := m.connects[id]
	if !ok {
		return
	}
	delete(m.connects, id)
	delete(m.addrs, conect.RemoteAddr)
}

func (m *ConnectManager) getConnect(id uuid.UUID) *transport.Connection {
	m.mx.Lock()
	defer m.mx.Unlock()
	return m.connects[id]
}

func (m *ConnectManager) addConnect(
	conect *transport.Connection,
) (uuid.UUID, bool) {
	m.mx.Lock()
	defer m.mx.Unlock()
	select {
	case <-m.Lifecycle.Exit:
		return uuid.Nil(), false
	default:
		if id, ok := m.addrs[conect.RemoteAddr]; ok {
			return id, false
		}
		id := uuid.New()
		m.addrs[conect.RemoteAddr] = id
		m.connects[id] = conect
		return id, true
	}
}

func (m *ConnectManager) watchConnect(
	ctx context.Context,
	id uuid.UUID,
	clientResult <-chan error,
) {
	conect := m.getConnect(id)
	if conect == nil {
		return
	}
	defer m.deleteConnect(id)
	ready := conect.Lifecycle.Ready
	done := conect.Lifecycle.Done
	recv := conect.Transport.Recv
	if clientResult != nil {
		done = nil
	}
	for {
		var err error
		select {
		case <-ctx.Done():
			conect.Close()
			return
		case err = <-clientResult:
		case <-ready:
			ready = nil
			event := domain.NewEventEventConnectReady(id, conect.RemoteAddr)
			if !m.publish(ctx, event) {
				conect.Close()
				return
			}
			continue
		case <-done:
			err = conect.Err
		case msg, ok := <-recv:
			if !ok {
				recv = nil
				continue
			}
			event := domain.NewEventMessageReceived(
				id, conect.RemoteAddr, string(msg),
			)
			if !m.publish(ctx, event) {
				conect.Close()
				return
			}
			continue
		}
		m.deleteConnect(id)
		event := domain.NewEventConnectionClosed(id, conect.RemoteAddr, err)
		m.publish(ctx, event)
		return
	}
}

func (m *ConnectManager) waitStartServer(
	ctx context.Context,
	errCh chan error,
	ready chan struct{},
) error {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()

	case <-timer.C:
		if err := ctx.Err(); err != nil {
			return err
		}
		return domain.ErrTimout

	case err, ok := <-errCh:
		if !ok || err == nil {
			return domain.ErrServerError
		}
		return err

	case <-ready:
		return ctx.Err()
	}
}

func (m *ConnectManager) CancelServer(
	ctx context.Context,
	cancel context.CancelFunc,
) {
	select {
	case <-ctx.Done():
	case <-m.Lifecycle.Exit:
	}
	cancel()
}

func (m *ConnectManager) readServerConnect(
	ctx context.Context,
	incoming chan *transport.Connection,
	errCh chan error,
) {
	for {
		select {
		case <-ctx.Done():
			return
		case err, ok := <-errCh:
			if ok && err != nil {
				event := domain.NewEventServerError(err)
				m.publish(ctx, event)
			}
			return
		case conect, ok := <-incoming:
			if !ok {
				return
			}
			id, added := m.addConnect(conect)
			if !added {
				conect.Close()
				continue
			}
			event := domain.NewEventConnectionRequested(id, conect.RemoteAddr)
			if !m.publish(ctx, event) {
				conect.Close()
				m.deleteConnect(id)
				return
			}
			go m.watchConnect(ctx, id, nil)
		}
	}
}
