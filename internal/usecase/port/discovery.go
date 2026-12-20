package port

import (
	"context"
	"net"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

type Discover interface {
	GetServers() map[uuid.UUID]string
	FindServers(context.Context, net.IP) error
	ReadInterfaces() ([]domain.InterfaceAddress, error)
	FindClient(context.Context, chan<- error) error
}
