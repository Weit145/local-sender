package usecase

import (
	"context"
	"net"
	"net/netip"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func canonicalAddress(address string) (string, error) {
	host, port, err := net.SplitHostPort(strings.TrimSpace(address))
	if err != nil || host == "" {
		return "", ErrInvalidAddress
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return "", ErrInvalidAddress
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		host = ip.Unmap().String()
	} else {
		host = strings.ToLower(strings.TrimSuffix(host, "."))
		if len(host) > 253 {
			return "", ErrInvalidAddress
		}
		for _, label := range strings.Split(host, ".") {
			if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
				return "", ErrInvalidAddress
			}
			for _, c := range label {
				if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
					return "", ErrInvalidAddress
				}
			}
		}
	}
	return net.JoinHostPort(host, strconv.Itoa(n)), nil
}

func (u *Usecase) ListInterfaces() ([]InterfaceAddress, error) {
	interfaces, err := u.disc.ReadInterfaces()
	if err != nil {
		return nil, err
	}
	result := make([]InterfaceAddress, 0, len(interfaces)+1)
	for _, iface := range interfaces {
		if iface.Network == nil || iface.Network.IP.To4() == nil {
			continue
		}
		result = append(result, InterfaceAddress{Name: iface.Name, IP: iface.Network.IP.String(), Network: iface.Network.String()})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Name == result[j].Name {
			return result[i].IP < result[j].IP
		}
		return result[i].Name < result[j].Name
	})
	// The transport supports explicit loopback searches, including local instances.
	if !slices.ContainsFunc(result, func(i InterfaceAddress) bool { return i.IP == "127.0.0.1" }) {
		result = append(result, InterfaceAddress{Name: "Loopback", IP: "127.0.0.1", Network: "127.0.0.0/8"})
	}
	return result, nil
}

func (u *Usecase) ListDevices() []Device {
	u.mu.Lock()
	defer u.mu.Unlock()
	return slices.Clone(u.devices)
}

func (u *Usecase) DiscoverDevices(ctx context.Context, localIP string) ([]Device, error) {
	ip := net.ParseIP(localIP)
	if ip == nil || ip.To4() == nil {
		return nil, ErrInvalidAddress
	}
	ctx, finish, err := u.begin(ctx)
	if err != nil {
		return nil, err
	}
	defer finish()
	u.mu.Lock()
	if u.searching {
		u.mu.Unlock()
		return nil, ErrSearchInProgress
	}
	u.searching = true
	u.mu.Unlock()
	defer func() { u.mu.Lock(); u.searching = false; u.mu.Unlock() }()
	err = u.disc.FindServers(ctx, ip)
	result := make([]Device, 0)
	for sender, data := range u.disc.GetServers() {
		if net.ParseIP(sender) == nil {
			continue
		}
		payload, ok := strings.CutPrefix(data, "MY_TCP_PORT:")
		if !ok {
			continue
		}
		_, port, parseErr := net.SplitHostPort(payload)
		if parseErr != nil {
			continue
		}
		addr, parseErr := canonicalAddress(net.JoinHostPort(sender, port))
		if parseErr == nil {
			result = append(result, Device{IP: sender, Address: addr})
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Address < result[j].Address })
	u.mu.Lock()
	if !u.stopping {
		u.devices = result
	}
	u.mu.Unlock()
	return slices.Clone(result), err
}
