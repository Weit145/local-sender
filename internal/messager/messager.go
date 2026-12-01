package messager

import (
	"context"
	"sync"
	"uuid"

	"github.com/Weit145/local-sender/internal/connect"
)

type Connect interface {
	ClientConnect(context.Context, string, *connect.Connection) error
	ListenServer(context.Context, chan<- *connect.Connection, chan<- error) error
}

type Addr struct {
	mx    sync.Mutex
	addrs map[string]uuid.UUID
}

type Connects struct {
	mx       sync.Mutex
	connects map[uuid.UUID]*connect.Connection
}

type Messager struct {
	con     Connect
	addr    Addr
	connect Connects
}

func NewMessager(con Connect) *Messager {
	return &Messager{
		con:     con,
		addr:    Addr{addrs: make(map[string]uuid.UUID)},
		connect: Connects{connects: make(map[uuid.UUID]*connect.Connection)},
	}
}

func (m *Messager) addConnect(conect *connect.Connection) uuid.UUID {
	m.addr.mx.Lock()
	defer m.addr.mx.Unlock()
	if val, ok := m.addr.addrs[conect.RemoteAddr]; ok {
		return val
	}
	id := uuid.New()
	m.addr.addrs[conect.RemoteAddr] = id
	m.connect.mx.Lock()
	defer m.connect.mx.Unlock()
	m.connect.connects[id] = conect
	return id
}
