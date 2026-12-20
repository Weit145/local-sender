package usecase

import (
	"context"
	"net"
	"slices"
	"sort"
	"strings"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

func (u *Usecase) Discover(ctx context.Context, localIP string) ([]domain.Device, error) {
	ip, err := domain.ParseIPv4(localIP)
	if err != nil {
		return nil, err
	}
	if err := u.disc.FindServers(ctx, ip); err != nil {
		return nil, err
	}
	return listServers(u.disc.GetServers()), nil
}

func (u *Usecase) ListInterfaces() ([]domain.InterfaceAddress, error) {
	interfaces, err := u.disc.ReadInterfaces()
	if err != nil {
		return nil, err
	}
	result := make([]domain.InterfaceAddress, 0, len(interfaces)+1)
	for _, iface := range interfaces {
		if iface.Network == nil || iface.Network.IP.To4() == nil {
			continue
		}
		result = append(result, iface)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Name == result[j].Name {
			return result[i].IP() < result[j].IP()
		}
		return result[i].Name < result[j].Name
	})
	if !slices.ContainsFunc(result, func(a domain.InterfaceAddress) bool { return a.IP() == "127.0.0.1" }) {
		result = append(result, domain.InterfaceAddress{
			Name:    "Loopback",
			Network: &net.IPNet{IP: net.IPv4(127, 0, 0, 1), Mask: net.CIDRMask(8, 32)},
		})
	}
	return result, nil
}

func listServers(servers map[uuid.UUID]string) []domain.Device {
	result := make([]domain.Device, 0, len(servers))
	for id, advertised := range servers {
		host, port, err := net.SplitHostPort(strings.TrimSpace(advertised))
		if err != nil || host == "" {
			continue
		}
		if parsed := net.ParseIP(host); parsed != nil && (parsed.IsUnspecified() || parsed.IsMulticast()) {
			continue
		}
		addr, err := domain.CanonicalAddress(net.JoinHostPort(host, port))
		if err != nil {
			continue
		}
		result = append(result, domain.NewDevice(id, addr))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Address() < result[j].Address() })
	return result
}
