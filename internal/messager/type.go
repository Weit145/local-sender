package messager

import "uuid"

// TODO в domain
type EventType string

const (
	EventConnectionRequested EventType = "connection_requested"
	EventMessageReceived     EventType = "message_received"
	EventConnectionClosed    EventType = "connection_closed"
	EventServerError         EventType = "server_error"
)

type Event struct {
	Type    EventType
	ID      uuid.UUID
	Address string
	Text    string
	Err     error
}

type Hub struct {
	out chan Event
}
