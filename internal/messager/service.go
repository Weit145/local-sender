package messager

import (
	"context"

	"github.com/Weit145/local-sender/internal/connect"
)

func (m *Messager) NewConnectServer(ctx context.Context, addr string) {
	conect := connect.NewConnection(addr)
	go m.con.ClientConnect(ctx, addr, conect)

}

// func (m *Messager)SendMessage()
