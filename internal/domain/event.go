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
	types  EventType
	device Device
	text   string
	err    error
}

func (e *Event) Type() EventType { return e.types }
func (e *Event) Device() Device  { return e.device }
func (e *Event) Text() string    { return e.text }
func (e *Event) Err() error      { return e.err }

func NewEventMessageReceived(
	device Device,
	text string,
) Event {
	return Event{
		types:  EventMessageReceived,
		device: device,
		text:   text,
	}
}

// NewEventMessageReceivedErr создаёт событие полученного сообщения, несущее
// ошибку (например, сбой записи в репозиторий) вместе с текстом сообщения.
func NewEventMessageReceivedErr(device Device, text string, err error) Event {
	return Event{types: EventMessageReceived, device: device, text: text, err: err}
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
