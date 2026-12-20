package usecase

import (
	"context"

	"github.com/Weit145/local-sender/internal/domain"
	"github.com/Weit145/local-sender/internal/usecase/port"
)

type Usecase struct {
	con  port.Messager
	disc port.Discover
	repo port.Repository
	out  chan domain.Event
}

func NewUsecase(con port.Messager, disc port.Discover, repo port.Repository) *Usecase {
	return &Usecase{con: con, disc: disc, repo: repo, out: make(chan domain.Event, 128)}
}

func (u *Usecase) Events() <-chan domain.Event { return u.out }

func (u *Usecase) Start(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := u.con.StartServer(ctx); err != nil {
		return err
	}
	ready := make(chan error, 1)
	go u.disc.FindClient(ctx, ready)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-ready:
		if err != nil {
			return err
		}
	}
	go u.pumpEvents(ctx)
	return nil
}

func (u *Usecase) Stop(ctx context.Context) error {
	return u.con.Stop(ctx)
}

func (u *Usecase) pumpEvents(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-u.con.Events():
			if !ok {
				return
			}
			if event.Type() == domain.EventMessageReceived {
				device := event.Device()
				if err := u.ensureDevice(ctx, device); err != nil {
					event = domain.NewEventMessageReceivedErr(device, event.Text(), err)
				} else {
					msg := domain.NewMessage(device, event.Text(), false)
					if err := u.repo.CreateMessage(ctx, msg); err != nil {
						event = domain.NewEventMessageReceivedErr(device, event.Text(), err)
					}
				}
			}
			select {
			case u.out <- event:
			case <-ctx.Done():
				return
			}
		}
	}
}
