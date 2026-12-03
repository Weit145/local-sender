package usecase

import "errors"

var (
	ErrNotRunning             = errors.New("not running")
	ErrAlreadyStarted         = errors.New("usecase already started")
	ErrInvalidAddress         = errors.New("invalid address")
	ErrInvalidConnectionState = errors.New("invalid connection state")
	ErrInvalidMessage         = errors.New("message must be a non-empty single line")
	ErrSearchInProgress       = errors.New("search already in progress")
)

type InterfaceAddress struct{ Name, IP, Network string }
type Device struct{ IP, Address string }
type ConnectionInfo struct {
	ID       string
	Address  string
	Incoming bool
	Status   string
}
type ConnectionRequest struct{ ID, Address string }

const (
	StatusConnecting       = "connecting"
	StatusAwaitingApproval = "awaiting_approval"
	StatusConnected        = "connected"
	StatusDisconnected     = "disconnected"
	EventConnectionChanged = "connection_changed"
	EventStateChanged      = "state_changed"
	EventConnectionReady   = "connection_ready"
	EventConnectionClosed  = "connection_closed"
	EventMessageReceived   = "message_received"
	EventError             = "error"
)

type Event struct {
	Type       string
	Connection ConnectionInfo
	Message    string
	Error      string
}
