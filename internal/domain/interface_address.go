package domain

import "net"

type InterfaceAddress struct {
	Name    string
	Network *net.IPNet
}

func (a InterfaceAddress) IP() string {
	if a.Network == nil {
		return ""
	}
	return a.Network.IP.String()
}

func (a InterfaceAddress) NetworkString() string {
	if a.Network == nil {
		return ""
	}
	return a.Network.String()
}
