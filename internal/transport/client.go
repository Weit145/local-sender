package transport

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/Weit145/local-sender/internal/domain"
)

func (c *Connector) ClientConnect(ctx context.Context, addr string, connection *Connection) (err error) {
	defer func() { connection.finish(err) }()
	if !c.addConnect(connection) {
		return domain.ErrDuplicate
	}
	defer c.removeConnect(addr, connection)
	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	stop := watchConnection(ctx, conn, connection)
	defer stop()
	reader := bufio.NewReader(conn)
	approval, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	switch strings.TrimSpace(approval) {
	case "ACCEPTED":
	case "REJECTED":
		return domain.ErrRejected
	default:
		return fmt.Errorf("unexpected approval: %q", approval)
	}
	connection.ready()
	return c.connectTCP(ctx, conn, reader, connection)
}
