package transport

import (
	"context"
	"errors"
	"sync"

	"github.com/Weit145/local-sender/internal/domain"
	"github.com/Weit145/local-sender/internal/messaging/dto"
)

type Approval struct {
	decision chan bool
	mx       sync.Mutex
	decided  bool
}

type Lifecycle struct {
	Ready chan struct{}
	Exit  chan struct{}
	Done  chan struct{}

	readyOnce sync.Once
	stopOnce  sync.Once
}

func (l *Lifecycle) MarkReady() {
	l.readyOnce.Do(func() {
		close(l.Ready)
	})
}

func (l *Lifecycle) Stop() {
	l.stopOnce.Do(func() {
		close(l.Exit)
	})
}

type Transport struct {
	Send chan dto.MessageDTO
	Recv chan dto.MessageDTO
}

type Connection struct {
	Device    domain.Device
	Lifecycle Lifecycle
	Transport Transport
	approval  Approval
	Err       error
}

func NewConnection(device domain.Device) *Connection {
	return &Connection{
		Device: device,
		Lifecycle: Lifecycle{
			Exit:  make(chan struct{}),
			Ready: make(chan struct{}),
			Done:  make(chan struct{}),
		},
		Transport: Transport{
			Send: make(chan dto.MessageDTO),
			Recv: make(chan dto.MessageDTO)},
		approval: Approval{
			decision: make(chan bool, 1),
			decided:  false,
		},
	}
}

func (c *Connection) ready() {
	c.Lifecycle.MarkReady()
}

func (c *Connection) finish(err error) {
	c.Err = err
	close(c.Lifecycle.Done)
}

func (c *Connection) Close() {
	c.Lifecycle.Stop()
}

func (c *Connection) Accept(ctx context.Context) error {
	c.approval.mx.Lock()
	defer c.approval.mx.Unlock()
	if c.approval.decided {
		return domain.ErrAlreadyApproval
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.Lifecycle.Done:
		return errors.Join(domain.ErrConnectDone, c.Err)
	case c.approval.decision <- true:
		c.approval.decided = true
		return nil
	}
}
func (c *Connection) Reject(ctx context.Context) error {
	c.approval.mx.Lock()
	defer c.approval.mx.Unlock()
	if c.approval.decided {
		return domain.ErrAlreadyApproval
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.Lifecycle.Done:
		return errors.Join(domain.ErrConnectDone, c.Err)
	case c.approval.decision <- false:
		c.approval.decided = true
		return nil
	}
}
