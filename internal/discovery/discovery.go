package discovery

import (
	"maps"
	"net"
	"slices"
	"sync"
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

type ServerInfo struct {
	IP   string
	Data string
}

type Servers struct {
	all map[uuid.UUID]string
	mx  sync.Mutex
}

type InterAdrr struct {
	all []domain.InterfaceAddress
	mx  sync.Mutex
}

type Discover struct {
	tcpAddr       string
	udpAddr       string
	broadcastAddr string
	uniqueID      uuid.UUID
	localIP       net.IP
	timeout       time.Duration
	servers       Servers
	interAdrr     InterAdrr
}

func NewDiscover(
	tcpAddr,
	udpAddr,
	broadcastAddr string,
	uniqueID uuid.UUID,
	timeout time.Duration,
) *Discover {
	return &Discover{
		tcpAddr:       tcpAddr,
		udpAddr:       udpAddr,
		broadcastAddr: broadcastAddr,
		timeout:       timeout,
		uniqueID:      uniqueID,
		servers:       Servers{all: make(map[uuid.UUID]string)},
	}
}

func (d *Discover) GetServers() map[uuid.UUID]string {
	d.servers.mx.Lock()
	defer d.servers.mx.Unlock()
	return maps.Clone(d.servers.all)
}

func (d *Discover) AddServer(id uuid.UUID, tcpAddr string) {
	d.servers.mx.Lock()
	defer d.servers.mx.Unlock()
	if _, ok := d.servers.all[id]; ok {
		return
	}
	d.servers.all[id] = tcpAddr
}

func (d *Discover) clearServers() {
	d.servers.mx.Lock()
	defer d.servers.mx.Unlock()
	clear(d.servers.all)
}

func (d *Discover) GetInterAdrr() []domain.InterfaceAddress {
	d.interAdrr.mx.Lock()
	defer d.interAdrr.mx.Unlock()
	return slices.Clone(d.interAdrr.all)
}

func (d *Discover) updateInterAdrr(newAdrr []domain.InterfaceAddress) {
	d.interAdrr.mx.Lock()
	defer d.interAdrr.mx.Unlock()
	clear(d.interAdrr.all)
	d.interAdrr.all = slices.Clone(newAdrr)
	return
}
