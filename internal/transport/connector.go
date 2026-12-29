package transport

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"sync"
	"uuid"

	"github.com/Weit145/local-sender/internal/messaging/dto"
)

type Connector struct {
	tcpAddr  string
	uniqueID uuid.UUID
	mx       sync.Mutex
	connects map[uuid.UUID]*Connection
}

func NewConnect(tcpAddr string, uniqueID uuid.UUID) *Connector {
	return &Connector{
		tcpAddr:  tcpAddr,
		uniqueID: uniqueID,
		mx:       sync.Mutex{},
		connects: make(map[uuid.UUID]*Connection),
	}
}

func (c *Connector) addConnect(conn *Connection) bool {
	c.mx.Lock()
	defer c.mx.Unlock()
	if _, ok := c.connects[conn.Device.Id()]; ok {
		return false
	}
	c.connects[conn.Device.Id()] = conn
	return true
}

func (c *Connector) removeConnect(conn *Connection) {
	c.mx.Lock()
	defer c.mx.Unlock()
	if c.connects[conn.Device.Id()] == conn {
		delete(c.connects, conn.Device.Id())
	}
}

func (c *Connector) connectTCP(ctx context.Context, conn net.Conn, reader *bufio.Reader, connection *Connection) error {
	sessionCtx, cancel := context.WithCancel(ctx)
	readDone := startReader(sessionCtx, conn, reader, connection)
	return exchangeTCP(sessionCtx, cancel, conn, connection, readDone)
}

func watchConnection(ctx context.Context, conn net.Conn, connection *Connection) func() {
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			conn.Close()
		case <-connection.Lifecycle.Exit:
			conn.Close()
		case <-done:
		}
	}()
	return func() { close(done) }
}

func startReader(ctx context.Context, conn net.Conn, reader *bufio.Reader, connection *Connection) <-chan error {
	done := make(chan error, 1)
	go func() {
		done <- readTCP(ctx, conn, reader, connection.Transport.Recv)
		close(done)
	}()
	return done
}

func exchangeTCP(ctx context.Context, cancel context.CancelFunc, conn net.Conn, connection *Connection, readDone <-chan error) error {
	writeDone := make(chan error, 1)
	go func() {
		writeDone <- writeTCP(ctx, conn, connection.Transport.Send)
		close(writeDone)
	}()
	var err error
	readFinished, writeFinished := false, false
	select {
	case <-ctx.Done():
		err = ctx.Err()
	case <-connection.Lifecycle.Exit:
	case err = <-readDone:
		readFinished = true
	case err = <-writeDone:
		writeFinished = true
	}
	cancel()
	conn.Close()
	if !readFinished {
		<-readDone
	}
	if !writeFinished {
		<-writeDone
	}
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

func readTCP(ctx context.Context, conn net.Conn, reader *bufio.Reader, recv chan<- dto.MessageDTO) error {
	for {
		text, err := reader.ReadBytes('\n')
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var msg dto.MessageDTO

		if err := json.Unmarshal(text, &msg); err != nil {
			return err
		}

		if len(text) > 0 {
			select {
			case recv <- msg:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if err != nil {
			return err
		}
	}
}

func writeTCP(ctx context.Context, conn net.Conn, send <-chan dto.MessageDTO) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-send:
			if !ok {
				return nil
			}
			encoder := json.NewEncoder(conn)
			if err := encoder.Encode(msg); err != nil {
				return err
			}
		}
	}
}
