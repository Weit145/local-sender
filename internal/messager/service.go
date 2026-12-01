package messager

import (
	"context"
	"errors"
	"uuid"

	"github.com/Weit145/local-sender/internal/connect"
)

// TODO в domain error
var ErrNotFound = errors.New("not found")

func (m *Messager) NewConnectClient(ctx context.Context, addr string) uuid.UUID {
	conect := connect.NewConnection(addr)
	id, added := m.addConnect(conect)
	if !added {
		return id
	}
	result := make(chan error, 1)
	go func() {
		result <- m.con.ClientConnect(ctx, addr, conect)
	}()
	go m.watchConnect(ctx, id, result)
	return id
}

func (m *Messager) NewConnectServer(ctx context.Context) {
	incoming := make(chan *connect.Connection, 100)
	errCh := make(chan error, 1)
	go m.con.ListenServer(ctx, incoming, errCh)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case err, ok := <-errCh:
				if ok && err != nil {
					m.publish(ctx, Event{Type: EventServerError, Err: err})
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
				if !m.publish(ctx, Event{
					Type:    EventConnectionRequested,
					ID:      id,
					Address: conect.RemoteAddr,
				}) {
					conect.Close()
					m.deleteConnect(id)
					return
				}
				go m.watchConnect(ctx, id, nil)
			}
		}
	}()
}

func (m *Messager) SendMessage(ctx context.Context, id uuid.UUID, text string) error {
	conect := m.getConnect(id)
	if conect == nil {
		return ErrNotFound
	}
	// TODO нужна проверка что соеденение подтвердили типа флага а канал убрать
	data := []byte(text)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case conect.Send <- data:
		return nil
	}
}

func (m *Messager) Accept(ctx context.Context, id uuid.UUID) error {
	conect := m.getConnect(id)
	if conect == nil {
		return ErrNotFound
	}
	data := []byte("ACCEPTED")
	select {
	case <-ctx.Done():
		return ctx.Err()
	case conect.Send <- data:
		return nil
	}
}

func (m *Messager) Reject(ctx context.Context, id uuid.UUID) error {
	conect := m.getConnect(id)
	if conect == nil {
		return ErrNotFound
	}
	data := []byte("REJECTED")
	select {
	case <-ctx.Done():
		return ctx.Err()
	case conect.Send <- data:
		return nil
	}
}
