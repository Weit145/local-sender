package domain

import (
	"net"
	"net/netip"
	"strconv"
	"strings"
)

// CanonicalAddress проверяет и нормализует адрес host:port.
func CanonicalAddress(address string) (string, error) {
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

// ParseIPv4 разбирает IPv4-адрес (например, локальный IP для discovery).
func ParseIPv4(s string) (net.IP, error) {
	ip := net.ParseIP(s)
	if ip == nil || ip.To4() == nil {
		return nil, ErrInvalidAddress
	}
	return ip, nil
}
