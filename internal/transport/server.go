package transport

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

func (c *Connector) ListenServer(ctx context.Context, incoming chan *Connection, errCh chan error, ready chan struct{}) {
	listener, err := net.Listen("tcp", c.tcpAddr)
	if err != nil {
		errCh <- err
		return
	}
	defer listener.Close()
	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()
	sessionsCtx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel()
	close(ready)
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				errCh <- ctx.Err()
				return
			}
			errCh <- err
			return
		}
		wg.Add(1)
		go func(conn net.Conn) {
			defer wg.Done()
			defer conn.Close()
			if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
				return
			}
			var rawID [36]byte
			if _, err := io.ReadFull(conn, rawID[:]); err != nil {
				return
			}
			id, err := uuid.Parse(string(rawID[:]))
			if err != nil {
				return
			}
			if err := conn.SetReadDeadline(time.Time{}); err != nil {
				return
			}
			device := domain.NewDevice(id, conn.RemoteAddr().String())
			connection := NewConnection(device)
			if !c.addConnect(connection) {
				conn.Close()
				return
			}
			select {
			case incoming <- connection:
				c.serverConnect(sessionsCtx, conn, connection)
			case <-ctx.Done():
				conn.Close()
				c.removeConnect(connection)
				connection.finish(ctx.Err())
			}
		}(conn)

	}
}

func (c *Connector) serverConnect(ctx context.Context, conn net.Conn, connection *Connection) (err error) {
	defer func() { connection.finish(err) }()
	defer conn.Close()
	defer c.removeConnect(connection)
	stop := watchConnection(ctx, conn, connection)
	defer stop()
	sessionCtx, cancel := context.WithCancel(ctx)
	readDone := startReader(sessionCtx, conn, bufio.NewReader(conn), connection)
	defer func() {
		cancel()
		conn.Close()
		<-readDone
	}()
	select {
	case err := <-readDone:
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	case <-ctx.Done():
		return ctx.Err()
	case <-connection.Lifecycle.Exit:
		return nil
	case message, ok := <-connection.approval.decision:
		if !ok {
			return nil
		}
		if err := conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
			return err
		}
		if !message {
			_, err := fmt.Fprintln(conn, "REJECTED")
			if err != nil {
				return err
			}
			return domain.ErrRejected
		}
		if _, err := fmt.Fprintln(conn, "ACCEPTED"); err != nil {
			return err
		}
		if err := conn.SetWriteDeadline(time.Time{}); err != nil {
			return err
		}
	}
	connection.ready()
	return exchangeTCP(sessionCtx, cancel, conn, connection, readDone)
}
