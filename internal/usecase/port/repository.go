package port

import (
	"context"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

type Repository interface {
	DeviceRepository
	MessageRepository
}

type DeviceRepository interface {
	CreateNewDevice(ctx context.Context, device domain.Device) error
	GetDeviceByID(ctx context.Context, id uuid.UUID) (domain.Device, error)
	GetDeviceByAddr(ctx context.Context, addr string) (domain.Device, error)
	GetDevices(ctx context.Context) ([]domain.Device, error)
}

type MessageRepository interface {
	CreateMessage(ctx context.Context, msg domain.Message) error
	GetMessage(ctx context.Context, id uuid.UUID) (domain.Message, error)
	GetMessages(ctx context.Context, deviceID uuid.UUID) ([]domain.Message, error)
}
