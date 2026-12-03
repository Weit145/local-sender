package domain

import (
	"uuid"
)

type EventType string

const (
	EventConnectionRequested EventType = "connection_requested"
	EventMessageReceived     EventType = "message_received"
	EventConnectionClosed    EventType = "connection_closed"
	EventServerError         EventType = "server_error"
	EventConnectReady        EventType = "ready connect"
)

type Event struct {
	types   EventType
	id      uuid.UUID
	address string
	text    string
	err     error
}

func (e *Event) Type() EventType { return e.types }
func (e *Event) Id() uuid.UUID   { return e.id }
func (e *Event) Address() string { return e.address }
func (e *Event) Text() string    { return e.text }
func (e *Event) Err() error      { return e.err }

func NewEventMessageReceived(
	id uuid.UUID,
	address, text string,
) Event {
	return Event{
		types:   EventMessageReceived,
		id:      id,
		address: address,
		text:    text,
	}
}

func NewEventConnectionClosed(
	id uuid.UUID,
	address string,
	err error,
) Event {
	return Event{
		types:   EventConnectionClosed,
		id:      id,
		address: address,
		err:     err,
	}
}

func NewEventServerError(
	err error,
) Event {
	return Event{
		types: EventServerError,
		err:   err,
	}
}

func NewEventConnectionRequested(
	id uuid.UUID,
	address string,
) Event {
	return Event{
		types:   EventConnectionRequested,
		id:      id,
		address: address,
	}
}

func NewEventEventConnectReady(
	id uuid.UUID,
	address string,
) Event {
	return Event{
		types:   EventConnectReady,
		id:      id,
		address: address,
	}
}
