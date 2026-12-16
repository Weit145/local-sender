package discovery

import (
	"context"
	"net"
	"strings"
	"uuid"
)

func (d *Discover) FindServers(parent context.Context, localIP net.IP) error {
	ctx, cancel := context.WithTimeout(parent, d.timeout)
	defer cancel()
	d.clearServers()
	if err := ctx.Err(); err != nil {
		return err
	}
	addr, err := net.ResolveUDPAddr("udp4", d.broadcastAddr)
	if err != nil {
		return err
	}
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: localIP})
	if err != nil {
		return err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	if _, err := conn.WriteToUDP([]byte("DISCOVER_SERVERS"), addr); err != nil {
		return err
	}
	buf := make([]byte, 1024)
	for {
		n, _, err := conn.ReadFromUDP(buf)
		if ctx.Err() != nil {
			if parent.Err() != nil {
				return parent.Err()
			}
			return nil
		}
		if err != nil {
			return err
		}
		parts := strings.SplitN(string(buf[:n]), ":", 3)
		if len(parts) != 3 || parts[0] != "MY_TCP_PORT" {
			continue
		}
		id, err := uuid.Parse(parts[1])
		if err != nil {
			return err
		}
		d.AddServer(id, parts[2])
	}
}
