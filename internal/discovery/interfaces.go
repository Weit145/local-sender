package discovery

import (
	"net"

	"github.com/Weit145/local-sender/internal/domain"
)

func (d *Discover) ReadInterfaces() ([]domain.InterfaceAddress, error) {
	result, err := ReadInterfaces()
	if err != nil {
		return nil, err
	}
	d.updateInterAdrr(result)
	return d.GetInterAdrr(), nil
}

func ReadInterfaces() ([]domain.InterfaceAddress, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	var result []domain.InterfaceAddress

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addresses, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, address := range addresses {
			network, ok := address.(*net.IPNet)
			if !ok || network.IP.To4() == nil {
				continue
			}
			result = append(result, domain.InterfaceAddress{Name: iface.Name, Network: network})
		}
	}
	return result, nil
}
