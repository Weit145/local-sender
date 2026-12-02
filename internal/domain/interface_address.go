package domain

import "net"

type InterfaceAddress struct {
	Name    string
	Network *net.IPNet
}
