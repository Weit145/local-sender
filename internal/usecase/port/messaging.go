package port

import (
	"context"

	"github.com/Weit145/local-sender/internal/domain"
)

type Messager interface {
	Connect(ctx context.Context, device domain.Device) error
	StartServer(ctx context.Context) error
	SendMessage(ctx context.Context, device domain.Device, msg domain.Message) error
	Accept(ctx context.Context, device domain.Device) error
	Reject(ctx context.Context, device domain.Device) error
	Disconnect(ctx context.Context, device domain.Device) error
	Stop(ctx context.Context) error
	Events() <-chan domain.Event
}
