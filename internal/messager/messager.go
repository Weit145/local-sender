package messager

import (
	"context"
	"sync"
	"uuid"

	"github.com/Weit145/local-sender/internal/connect"
)

type Connect interface {
	ClientConnect(context.Context, string, *connect.Connection) error
	ListenServer(context.Context, chan *connect.Connection, chan error)
}

type Messager struct {
	mx       sync.Mutex
	addrs    map[string]uuid.UUID
	connects map[uuid.UUID]*connect.Connection
	con      Connect
	hub      Hub //TODO раскрыть
}

func NewMessager(con Connect) *Messager {
	return &Messager{
		con:      con,
		addrs:    make(map[string]uuid.UUID),
		connects: make(map[uuid.UUID]*connect.Connection),
		hub:      Hub{out: make(chan Event, 100)},
	}
}

func (m *Messager) addConnect(conect *connect.Connection) (uuid.UUID, bool) {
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

func (m *Messager) watchConnect(ctx context.Context, id uuid.UUID, clientResult <-chan error) {
	conect := m.getConnect(id)
	defer m.deleteConnect(id)
	done := conect.Done
	if clientResult != nil {
		done = nil
	}
	recv := conect.Recv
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
			if !m.publish(ctx, Event{
				Type:    EventMessageReceived,
				ID:      id,
				Address: conect.RemoteAddr,
				Text:    string(msg),
			}) {
				conect.Close()
				return
			}
			continue
		}
		m.deleteConnect(id)
		m.publish(ctx, Event{
			Type:    EventConnectionClosed,
			ID:      id,
			Address: conect.RemoteAddr,
			Err:     err,
		})
		return
	}
}

func (m *Messager) deleteConnect(id uuid.UUID) {
	m.mx.Lock()
	defer m.mx.Unlock()
	conect, ok := m.connects[id]
	if !ok {
		return
	}
	delete(m.connects, id)
	delete(m.addrs, conect.RemoteAddr)
}

func (m *Messager) getConnect(id uuid.UUID) *connect.Connection {
	m.mx.Lock()
	defer m.mx.Unlock()
	return m.connects[id]
}

func (m *Messager) publish(ctx context.Context, event Event) bool {
	if ctx.Err() != nil {
		return false
	}
	select {
	case m.hub.out <- event:
		return true
	case <-ctx.Done():
		return false
	}
}

func (m *Messager) Events() <-chan Event {
	return m.hub.out
}
