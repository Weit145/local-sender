package domain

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
	device  Device
	message Message
	err     error
}

func (e *Event) Type() EventType  { return e.types }
func (e *Event) Device() Device   { return e.device }
func (e *Event) Text() string     { return e.message.Text() }
func (e *Event) Message() Message { return e.message }
func (e *Event) Err() error       { return e.err }

func NewEventMessageReceived(msg Message) Event {
	return Event{
		types:   EventMessageReceived,
		device:  msg.Device(),
		message: msg,
	}
}

func (e Event) WithError(err error) Event {
	e.err = err
	return e
}

func NewEventConnectionClosed(
	device Device,
	err error,
) Event {
	return Event{
		types:  EventConnectionClosed,
		device: device,
		err:    err,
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
	device Device,
) Event {
	return Event{
		types:  EventConnectionRequested,
		device: device,
	}
}

func NewEventEventConnectReady(
	device Device,
) Event {
	return Event{
		types:  EventConnectReady,
		device: device,
	}
}
