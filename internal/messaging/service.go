package messaging

import (
	"context"
	"errors"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
	"github.com/Weit145/local-sender/internal/transport"
)

func (m *ConnectManager) Connect(ctx context.Context, addr string) uuid.UUID {
	conect := transport.NewConnection(addr)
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

func (m *ConnectManager) StartServer(ctx context.Context) {
	incoming := make(chan *transport.Connection, 100)
	errCh := make(chan error, 1)
	go m.con.ListenServer(ctx, incoming, errCh)
	go func() {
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
	}()
}

func (m *ConnectManager) SendMessage(ctx context.Context, id uuid.UUID, text string) error {
	conect := m.getConnect(id)
	if conect == nil {
		return domain.ErrNotFound
	}
	select {
	case <-conect.Lifecycle.Ready:
	default:
		return domain.ErrNotReady
	}
	data := []byte(text)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-conect.Lifecycle.Done:
		return errors.Join(domain.ErrConnectDone, conect.Err)
	case conect.Transport.Send <- data:
		return nil
	}
}

func (m *ConnectManager) Accept(ctx context.Context, id uuid.UUID) error {
	conect := m.getConnect(id)
	if conect == nil {
		return domain.ErrNotFound
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-conect.Lifecycle.Done:
		return errors.Join(domain.ErrConnectDone, conect.Err)
	default:
		return conect.Accept(ctx)
	}
}

func (m *ConnectManager) Reject(ctx context.Context, id uuid.UUID) error {
	conect := m.getConnect(id)
	if conect == nil {
		return domain.ErrNotFound
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-conect.Lifecycle.Done:
		return errors.Join(domain.ErrConnectDone, conect.Err)
	default:
		return conect.Reject(ctx)
	}
}
