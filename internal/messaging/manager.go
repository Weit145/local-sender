package messaging

import (
	"context"
	"sync"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
	"github.com/Weit145/local-sender/internal/transport"
)

type Connect interface {
	ClientConnect(context.Context, string, *transport.Connection) error
	ListenServer(context.Context, chan *transport.Connection, chan error)
}

type ConnectManager struct {
	mx       sync.Mutex
	addrs    map[string]uuid.UUID
	connects map[uuid.UUID]*transport.Connection
	con      Connect
	out      chan domain.Event
}

func NewConnectManager(con Connect) *ConnectManager {
	return &ConnectManager{
		con:      con,
		addrs:    make(map[string]uuid.UUID),
		connects: make(map[uuid.UUID]*transport.Connection),
		out:      make(chan domain.Event, 100),
	}
}

func (m *ConnectManager) addConnect(conect *transport.Connection) (uuid.UUID, bool) {
	m.mx.Lock()
	defer m.mx.Unlock()
	if id, ok := m.addrs[conect.RemoteAddr]; ok {
		return id, false
	}
	id := uuid.New()
	m.addrs[conect.RemoteAddr] = id
	m.connects[id] = conect
	return id, true
}

func (m *ConnectManager) watchConnect(ctx context.Context, id uuid.UUID, clientResult <-chan error) {
	conect := m.getConnect(id)
	defer m.deleteConnect(id)
	done := conect.Lifecycle.Done
	if clientResult != nil {
		done = nil
	}
	recv := conect.Transport.Recv
	for {
		var err error
		select {
		case <-ctx.Done():
			conect.Close()
			return
		case err = <-clientResult:
		case <-done:
			err = conect.Err
		case msg, ok := <-recv:
			if !ok {
				recv = nil
				continue
			}
			event := domain.NewEventMessageReceived(id, conect.RemoteAddr, string(msg))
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

func (m *ConnectManager) publish(ctx context.Context, event domain.Event) bool {
	if ctx.Err() != nil {
		return false
	}
	select {
	case m.out <- event:
		return true
	case <-ctx.Done():
		return false
	}
}

func (m *ConnectManager) Events() <-chan domain.Event { return m.out }
