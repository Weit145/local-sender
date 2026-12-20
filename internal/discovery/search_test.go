package discovery

import (
	"context"
	"net"
	"testing"
	"time"
	"uuid"
)

func TestFindServersUsesSenderIPForHostlessTCPAddress(t *testing.T) {
	t.Parallel()
	responder, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer responder.Close()

	peerID := uuid.New()
	ownID := uuid.New()
	go func() {
		buf := make([]byte, 1024)
		for {
			_, remote, err := responder.ReadFromUDP(buf)
			if err != nil {
				return
			}
			_, _ = responder.WriteToUDP([]byte("MY_TCP_PORT:"+peerID.String()+"::8080"), remote)
			_, _ = responder.WriteToUDP([]byte("MY_TCP_PORT:"+ownID.String()+"::8080"), remote)
		}
	}()

	d := NewDiscover(":8080", ":0", responder.LocalAddr().String(), ownID, 300*time.Millisecond)
	servers := make(chan map[uuid.UUID]string, 1)
	go func() {
		_ = d.FindServers(context.Background(), net.IPv4(127, 0, 0, 1))
		servers <- d.GetServers()
	}()

	select {
	case got := <-servers:
		if len(got) != 1 || got[peerID] != "127.0.0.1:8080" {
			t.Fatalf("servers = %v, want peer at 127.0.0.1:8080 without self", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("search did not finish")
	}
}
