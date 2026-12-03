package port

import (
	"context"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

type Messager interface {
	Connect(ctx context.Context, addr string) uuid.UUID
	StartServer(ctx context.Context) error
	SendMessage(ctx context.Context, id uuid.UUID, text string) error
	Accept(ctx context.Context, id uuid.UUID) error
	Reject(ctx context.Context, id uuid.UUID) error
	Disconnect(ctx context.Context, id uuid.UUID) error
	Stop(ctx context.Context) error
	Events() <-chan domain.Event
}
