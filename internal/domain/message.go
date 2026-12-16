package domain

import (
	"time"
	"uuid"
)

type Message struct {
	id       uuid.UUID
	device   Device
	outgoing bool
	msg      string
	createAt time.Time
}

func NewMessage(device Device, msg string, outgoing bool) Message {
	return Message{
		id:       uuid.New(),
		device:   device,
		outgoing: outgoing,
		msg:      msg,
		createAt: time.Now(),
	}
}

func FromMessage(
	id uuid.UUID,
	device Device,
	msg string,
	outgoing bool,
	createAt time.Time,
) Message {
	return Message{
		id:       id,
		device:   device,
		msg:      msg,
		outgoing: outgoing,
		createAt: createAt,
	}
}
