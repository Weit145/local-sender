package messaging

import (
	"context"
	"errors"

	"github.com/Weit145/local-sender/internal/domain"
	"github.com/Weit145/local-sender/internal/messaging/dto"
	"github.com/Weit145/local-sender/internal/transport"
)

func (m *ConnectManager) Connect(ctx context.Context, device domain.Device) error {
	conect := transport.NewConnection(device)
	if err := m.addConnect(conect); err != nil {
		return err
	}
	result := make(chan error, 1)
	go func() {
		result <- m.con.ClientConnect(ctx, device.Address(), conect)
	}()
	go m.watchConnect(ctx, conect.Device.Id(), result)
	return nil
}

func (m *ConnectManager) StartServer(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mx.Lock()
	select {
	case <-m.Lifecycle.Exit:
		m.mx.Unlock()
		return domain.ErrManagerStopped
	default:
	}
	if m.Lifecycle.serverStarted {
		m.mx.Unlock()
		return domain.ErrServerAlreadyStarted
	}
	m.Lifecycle.serverStarted = true
	m.mx.Unlock()

	incoming := make(chan *transport.Connection, 100)
	errCh := make(chan error, 1)
	ready := make(chan struct{})

	serverCtx, cancel := context.WithCancel(ctx)

	go func() {
		defer close(m.Lifecycle.Done)
		defer cancel()
		m.con.ListenServer(serverCtx, incoming, errCh, ready)
	}()

	go m.CancelServer(serverCtx, cancel)

	err := m.waitStartServer(ctx, errCh, ready)
	if err != nil {
		cancel()
		return err
	}

	go m.readServerConnect(ctx, incoming, errCh)
	return nil
}

func (m *ConnectManager) SendMessage(ctx context.Context, device domain.Device, msg domain.Message) error {
	conect := m.getConnect(device.Id())
	if conect == nil {
		return domain.ErrNotFound
	}
	select {
	case <-conect.Lifecycle.Ready:
	default:
		return domain.ErrNotReady
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-conect.Lifecycle.Done:
		return errors.Join(domain.ErrConnectDone, conect.Err)
	case conect.Transport.Send <- dto.MessageDTO{
		ID:   msg.Id(),
		Text: msg.Text(),
	}:
		return nil
	}
}

func (m *ConnectManager) Accept(ctx context.Context, device domain.Device) error {
	conect := m.getConnect(device.Id())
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

func (m *ConnectManager) Reject(ctx context.Context, device domain.Device) error {
	conect := m.getConnect(device.Id())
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

func (m *ConnectManager) Disconnect(ctx context.Context, device domain.Device) error {
	conect := m.getConnect(device.Id())
	if conect == nil {
		return domain.ErrNotFound
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-conect.Lifecycle.Done:
		return errors.Join(domain.ErrConnectDone, conect.Err)
	default:
		conect.Close()
		return nil
	}
}

func (m *ConnectManager) Stop(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mx.Lock()
	m.closeStop()
	serverStarted := m.Lifecycle.serverStarted
	waitClose := make([]<-chan struct{}, 0, len(m.connects))
	for _, conect := range m.connects {
		conect.Close()
		waitClose = append(waitClose, conect.Lifecycle.Done)
	}
	m.mx.Unlock()

	for _, done := range waitClose {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-done:
		}
	}

	if serverStarted {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-m.Lifecycle.Done:
		}
	}
	return nil
}
