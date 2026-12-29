// Package desktop adapts the usecase networking backend to the Wails frontend.
// It deliberately has no GUI imports, allowing its lifecycle to be tested
// without a display.
package desktop

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/discovery"
	"github.com/Weit145/local-sender/internal/domain"
	"github.com/Weit145/local-sender/internal/messaging"
	"github.com/Weit145/local-sender/internal/repositories/storage/sqlite"
	"github.com/Weit145/local-sender/internal/transport"
	"github.com/Weit145/local-sender/internal/usecase"
)

const (
	statusConnecting       = "connecting"
	statusAwaitingApproval = "awaiting_approval"
	statusConnected        = "connected"
	statusDisconnected     = "disconnected"

	defaultMaxAttachmentBytes = 32 << 20
	maxMessages               = 1000
)

var errNotRunning = errors.New("network not running")

type messagingConnector struct {
	*transport.Connector
}

func (c messagingConnector) ClientConnect(ctx context.Context, _ string, conn *transport.Connection) error {
	return c.Connector.ClientConnect(ctx, conn)
}

type NetworkInterface struct {
	Name    string `json:"Name"`
	IP      string `json:"IP"`
	Network string `json:"Network"`
}

type Device struct {
	ID      string `json:"ID"`
	IP      string `json:"IP"`
	Address string `json:"Address"`
}

type Connection struct {
	ID       string `json:"ID"`
	Address  string `json:"Address"`
	Incoming bool   `json:"Incoming"`
	Status   string `json:"Status"`
}

type ConnectionRequest struct {
	ID      string `json:"ID"`
	Address string `json:"Address"`
}

type Message struct {
	ID            uint64 `json:"id"`
	ConnectionID  string `json:"connectionID"`
	Text          string `json:"text"`
	Outgoing      bool   `json:"outgoing"`
	Time          string `json:"time"`
	FileName      string `json:"fileName"`
	FileSize      int64  `json:"fileSize"`
	FileAvailable bool   `json:"fileAvailable"`
}

type State struct {
	Revision    uint64              `json:"revision"`
	Generation  uint64              `json:"generation"`
	Hostname    string              `json:"hostname"`
	Platform    string              `json:"platform"`
	Running     bool                `json:"running"`
	Error       string              `json:"error"`
	Settings    Settings            `json:"settings"`
	Interfaces  []NetworkInterface  `json:"interfaces"`
	Devices     []Device            `json:"devices"`
	Connections []Connection        `json:"connections"`
	Requests    []ConnectionRequest `json:"requests"`
	Messages    []Message           `json:"messages"`
	Searching   bool                `json:"searching"`
	Connecting  []string            `json:"connecting"`
}

type operation struct {
	id     uint64
	cancel context.CancelFunc
}

type cancelEntry struct {
	id     uint64
	cancel context.CancelFunc
}

type opHandle struct {
	service    *usecase.Usecase
	serviceCtx context.Context
	ctx        context.Context
	id         uint64
	finish     func()
}

type App struct {
	lifecycle sync.Mutex
	mu        sync.Mutex
	wg        sync.WaitGroup

	ctx           context.Context
	cancel        context.CancelFunc
	service       *usecase.Usecase
	serviceCtx    context.Context
	serviceCancel context.CancelFunc
	repo          *sqlite.Repository

	path     string
	dbPath   string
	uniqueID uuid.UUID
	emit     func(State)
	hostname string

	settings    Settings
	closed      bool
	initialized bool
	running     bool
	generation  uint64
	revision    uint64
	nextID      uint64
	lastError   string

	operations         map[string]operation
	pendingCancels     map[string]cancelEntry
	connCancels        map[string]cancelEntry
	connections        map[string]Connection
	earlyConnections   map[string]Connection
	devices            []Device
	tracker            map[uuid.UUID]domain.Device
	messages           []Message
	attachments        map[uint64][]byte
	attachmentPaths    map[uint64]string
	attachmentBytes    int64
	maxAttachmentBytes int64
	dialogs            fileDialogs
	openFile           func(string) error
}

func New(path string, emit func(State)) *App {
	settings, err := loadSettings(path)
	ctx, cancel := context.WithCancel(context.Background())
	hostname, _ := os.Hostname()
	a := &App{
		ctx:                ctx,
		cancel:             cancel,
		path:               path,
		dbPath:             databasePath(path),
		uniqueID:           uuid.New(),
		emit:               emit,
		hostname:           hostname,
		settings:           settings,
		operations:         make(map[string]operation),
		pendingCancels:     make(map[string]cancelEntry),
		connCancels:        make(map[string]cancelEntry),
		connections:        make(map[string]Connection),
		earlyConnections:   make(map[string]Connection),
		devices:            make([]Device, 0),
		tracker:            make(map[uuid.UUID]domain.Device),
		messages:           make([]Message, 0),
		attachments:        make(map[uint64][]byte),
		attachmentPaths:    make(map[uint64]string),
		maxAttachmentBytes: defaultMaxAttachmentBytes,
		dialogs:            wailsFileDialogs{},
		openFile:           openWithSystemApp,
	}
	if err != nil {
		a.settings = DefaultSettings()
		a.lastError = "Не удалось прочитать настройки: " + err.Error()
	}
	return a
}

func (a *App) Initialize() State {
	a.lifecycle.Lock()
	a.mu.Lock()
	initialized, closed := a.initialized, a.closed
	a.initialized = true
	a.mu.Unlock()
	if !initialized && !closed {
		if err := a.start(); err != nil {
			a.mu.Lock()
			a.lastError = err.Error()
			a.mu.Unlock()
		}
	}
	a.lifecycle.Unlock()
	return a.Snapshot()
}

// start and stop require lifecycle to be held. Each generation owns its own
// usecase and context, so late events cannot overwrite the new state.
func (a *App) start() error {
	a.mu.Lock()
	settings := a.settings
	repo := a.repo
	a.mu.Unlock()

	ctx, cancel := context.WithCancel(a.ctx)

	if repo == nil {
		if dir := filepath.Dir(a.dbPath); dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				cancel()
				return fmt.Errorf("не удалось создать каталог базы данных: %w", err)
			}
		}
		opened, err := sqlite.NewRepository(ctx, a.dbPath)
		if err != nil {
			cancel()
			return fmt.Errorf("не удалось открыть базу данных: %w", err)
		}
		repo = opened
		a.mu.Lock()
		a.repo = repo
		a.mu.Unlock()
	}

	manager := messaging.NewConnectManager(messagingConnector{transport.NewConnect(settings.TCPAddress, a.uniqueID)})
	discover := discovery.NewDiscover(
		settings.TCPAddress,
		settings.UDPAddress,
		settings.BroadcastAddress,
		a.uniqueID,
		time.Duration(settings.SearchTimeout)*time.Second,
	)
	service := usecase.NewUsecase(manager, discover, repo)
	if err := service.Start(ctx); err != nil {
		cancel()
		stopCtx, stop := context.WithTimeout(context.Background(), 6*time.Second)
		_ = service.Stop(stopCtx)
		stop()
		return fmt.Errorf("не удалось запустить сеть: %w", err)
	}

	a.mu.Lock()
	a.service = service
	a.serviceCtx = ctx
	a.serviceCancel = cancel
	a.running = true
	a.generation++
	a.clearSessionLocked()
	a.mu.Unlock()

	a.wg.Add(1)
	go a.runEvents(service, ctx)
	return nil
}

func (a *App) stop() error {
	a.mu.Lock()
	service, cancel := a.service, a.serviceCancel
	a.service = nil
	a.serviceCtx = nil
	a.serviceCancel = nil
	a.running = false
	for _, op := range a.operations {
		op.cancel()
	}
	clear(a.operations)
	for key, entry := range a.pendingCancels {
		entry.cancel()
		delete(a.pendingCancels, key)
	}
	for key, entry := range a.connCancels {
		entry.cancel()
		delete(a.connCancels, key)
	}
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if service != nil {
		ctx, stop := context.WithTimeout(context.Background(), 6*time.Second)
		defer stop()
		return service.Stop(ctx)
	}
	return nil
}

func (a *App) Close() {
	a.lifecycle.Lock()
	defer a.lifecycle.Unlock()
	a.mu.Lock()
	a.closed = true
	a.cancel()
	a.mu.Unlock()
	if err := a.stop(); err != nil {
		a.mu.Lock()
		a.lastError = err.Error()
		a.mu.Unlock()
	}
	a.wg.Wait()
	a.mu.Lock()
	repo := a.repo
	a.repo = nil
	a.mu.Unlock()
	if repo != nil {
		if err := repo.Close(); err != nil {
			a.mu.Lock()
			a.lastError = err.Error()
			a.mu.Unlock()
		}
	}
}

func (a *App) clearSessionLocked() {
	a.connections = make(map[string]Connection)
	a.earlyConnections = make(map[string]Connection)
	a.devices = make([]Device, 0)
	a.tracker = make(map[uuid.UUID]domain.Device)
	a.messages = make([]Message, 0)
	a.attachments = make(map[uint64][]byte)
	a.attachmentPaths = make(map[uint64]string)
	a.attachmentBytes = 0
}

func (a *App) Snapshot() State {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.revision++

	devices := slices.Clone(a.devices)
	if devices == nil {
		devices = make([]Device, 0)
	}
	messages := slices.Clone(a.messages)
	if messages == nil {
		messages = make([]Message, 0)
	}
	result := State{
		Revision:    a.revision,
		Generation:  a.generation,
		Hostname:    a.hostname,
		Platform:    runtime.GOOS,
		Running:     a.running,
		Error:       a.lastError,
		Settings:    a.settings,
		Interfaces:  make([]NetworkInterface, 0),
		Devices:     devices,
		Connections: make([]Connection, 0, len(a.connections)),
		Requests:    make([]ConnectionRequest, 0),
		Messages:    messages,
		Searching:   false,
		Connecting:  make([]string, 0),
	}
	if a.service != nil && a.running {
		if interfaces, err := a.service.ListInterfaces(); err == nil {
			for _, iface := range interfaces {
				result.Interfaces = append(result.Interfaces, NetworkInterface{
					Name:    iface.Name,
					IP:      iface.IP(),
					Network: iface.NetworkString(),
				})
			}
		}
	}
	for _, connection := range a.connections {
		result.Connections = append(result.Connections, connection)
		if connection.Incoming && connection.Status == statusAwaitingApproval {
			result.Requests = append(result.Requests, ConnectionRequest{
				ID:      connection.ID,
				Address: connection.Address,
			})
		}
		if !connection.Incoming && connection.Status == statusConnecting {
			result.Connecting = append(result.Connecting, connection.Address)
		}
	}
	sort.Slice(result.Connections, func(i, j int) bool {
		if result.Connections[i].Address == result.Connections[j].Address {
			return result.Connections[i].ID < result.Connections[j].ID
		}
		return result.Connections[i].Address < result.Connections[j].Address
	})
	sort.Slice(result.Requests, func(i, j int) bool {
		if result.Requests[i].Address == result.Requests[j].Address {
			return result.Requests[i].ID < result.Requests[j].ID
		}
		return result.Requests[i].Address < result.Requests[j].Address
	})
	sort.Strings(result.Connecting)
	for key := range a.operations {
		if key == "search" {
			result.Searching = true
		}
	}
	return result
}

func (a *App) publish() {
	state := a.Snapshot()
	if a.emit != nil {
		a.emit(state)
	}
}

func (a *App) runEvents(service *usecase.Usecase, ctx context.Context) {
	defer a.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-service.Events():
			if !ok {
				return
			}
			a.mu.Lock()
			if a.service != service {
				a.mu.Unlock()
				continue
			}
			a.applyEventLocked(event)
			a.mu.Unlock()
			a.publish()
		}
	}
}

func (a *App) applyEventLocked(event domain.Event) {
	device := event.Device()
	id := device.Id()
	deviceID := id.String()
	if id != uuid.Nil() {
		a.tracker[id] = device
	}
	switch event.Type() {
	case domain.EventConnectionRequested:
		delete(a.earlyConnections, deviceID)
		connection, ok := a.connections[deviceID]
		if !ok {
			connection = Connection{ID: deviceID}
		}
		connection.Address = device.Address()
		connection.Incoming = true
		connection.Status = statusAwaitingApproval
		a.connections[deviceID] = connection
	case domain.EventConnectReady:
		connection, ok := a.connections[deviceID]
		if !ok {
			a.earlyConnections[deviceID] = Connection{
				ID:      deviceID,
				Address: device.Address(),
				Status:  statusConnected,
			}
			break
		}
		if connection.Status == statusDisconnected {
			break
		}
		connection.Status = statusConnected
		a.connections[deviceID] = connection
	case domain.EventConnectionClosed:
		connection, ok := a.connections[deviceID]
		if !ok {
			if !errors.Is(event.Err(), context.Canceled) {
				a.earlyConnections[deviceID] = Connection{
					ID:      deviceID,
					Address: device.Address(),
					Status:  statusDisconnected,
				}
			}
			break
		}
		connection.Status = statusDisconnected
		a.connections[deviceID] = connection
		if entry, ok := a.connCancels[deviceID]; ok {
			entry.cancel()
			delete(a.connCancels, deviceID)
		}
	case domain.EventMessageReceived:
		message := event.Message()
		if attachment, ok := message.Attachment(); ok {
			if a.attachmentBytes+int64(attachment.Size()) > a.maxAttachmentBytes {
				a.lastError = "Превышен лимит хранения вложений. Файл не получен."
			} else {
				a.appendAttachmentMessageLocked(deviceID, attachment, false)
			}
		} else {
			a.appendMessageLocked(deviceID, message.Text(), false)
		}
	case domain.EventServerError:
		if event.Err() != nil {
			a.lastError = event.Err().Error()
		}
	}
	if event.Err() != nil && event.Type() != domain.EventServerError {
		if errors.Is(event.Err(), context.Canceled) {
			return
		}
		incoming := false
		if connection, ok := a.connections[deviceID]; ok {
			incoming = connection.Incoming
		}
		if !(incoming && errors.Is(event.Err(), domain.ErrRejected)) {
			a.lastError = event.Err().Error()
		}
	}
}

func (a *App) appendMessageLocked(connectionID, text string, outgoing bool) {
	a.nextID++
	a.messages = append(a.messages, Message{
		ID:           a.nextID,
		ConnectionID: connectionID,
		Text:         text,
		Outgoing:     outgoing,
		Time:         time.Now().Format(time.RFC3339Nano),
	})
	a.trimMessagesLocked()
}

func (a *App) appendAttachmentMessageLocked(connectionID string, attachment domain.Attachment, outgoing bool) uint64 {
	a.nextID++
	id := a.nextID
	a.messages = append(a.messages, Message{
		ID:           id,
		ConnectionID: connectionID,
		Text:         attachment.Name(),
		Outgoing:     outgoing,
		Time:         time.Now().Format(time.RFC3339Nano),
		FileName:     attachment.Name(),
		FileSize:     int64(attachment.Size()),
	})
	if !outgoing {
		a.attachments[id] = attachment.Data()
		a.attachmentBytes += int64(attachment.Size())
	}
	a.trimMessagesLocked()
	return id
}

func (a *App) trimMessagesLocked() {
	if len(a.messages) <= maxMessages {
		return
	}
	drop := len(a.messages) - maxMessages
	for _, message := range a.messages[:drop] {
		if data, ok := a.attachments[message.ID]; ok {
			delete(a.attachments, message.ID)
			a.attachmentBytes -= int64(len(data))
		}
		delete(a.attachmentPaths, message.ID)
	}
	a.messages = slices.Clone(a.messages[drop:])
}

func (a *App) beginWithTimeout(key string, timeout time.Duration) (*opHandle, error) {
	a.mu.Lock()
	if a.closed || a.service == nil || !a.running {
		a.mu.Unlock()
		return nil, errNotRunning
	}
	if _, exists := a.operations[key]; exists {
		a.mu.Unlock()
		return nil, fmt.Errorf("операция уже выполняется")
	}
	var (
		ctx    context.Context
		cancel context.CancelFunc
	)
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(a.ctx, timeout)
	} else {
		ctx, cancel = context.WithCancel(a.ctx)
	}
	a.nextID++
	id := a.nextID
	a.operations[key] = operation{id: id, cancel: cancel}
	service := a.service
	serviceCtx := a.serviceCtx
	a.wg.Add(1)
	a.mu.Unlock()
	a.publish()

	finished := false
	finish := func() {
		if finished {
			return
		}
		finished = true
		cancel()
		a.mu.Lock()
		if op, ok := a.operations[key]; ok && op.id == id {
			delete(a.operations, key)
		}
		a.mu.Unlock()
		a.publish()
		a.wg.Done()
	}
	return &opHandle{
		service:    service,
		serviceCtx: serviceCtx,
		ctx:        ctx,
		id:         id,
		finish:     finish,
	}, nil
}

func (a *App) begin(key string) (*opHandle, error) {
	return a.beginWithTimeout(key, 60*time.Second)
}

func (a *App) cancelOperation(key string) {
	a.mu.Lock()
	if op, ok := a.operations[key]; ok {
		op.cancel()
	}
	a.mu.Unlock()
}

func addressHost(address string) string {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return address
	}
	return host
}

func deviceToState(device domain.Device) Device {
	address := device.Address()
	return Device{
		ID:      device.Id().String(),
		IP:      addressHost(address),
		Address: address,
	}
}

func (a *App) Discover(ip string) error {
	h, err := a.beginWithTimeout("search", 0)
	if err != nil {
		return err
	}
	defer h.finish()
	devices, err := h.service.Discover(h.ctx, ip)
	if err != nil {
		return err
	}
	converted := make([]Device, 0, len(devices))
	for _, device := range devices {
		converted = append(converted, deviceToState(device))
	}
	a.mu.Lock()
	if a.service == h.service {
		a.devices = converted
		for _, device := range devices {
			a.tracker[device.Id()] = device
		}
	}
	a.mu.Unlock()
	return nil
}

func (a *App) CancelSearch() {
	a.cancelOperation("search")
}

func (a *App) Connect(addr string) (Connection, error) {
	h, err := a.begin("connect:" + addr)
	if err != nil {
		return Connection{}, err
	}
	connCtx, connCancel := context.WithCancel(h.serviceCtx)
	canonical := addr
	if parsed, parseErr := domain.CanonicalAddress(addr); parseErr == nil {
		canonical = parsed
	}

	a.mu.Lock()
	if a.service != h.service || !a.running || a.closed {
		a.mu.Unlock()
		connCancel()
		h.finish()
		return Connection{}, errNotRunning
	}
	for id, connection := range a.earlyConnections {
		if connection.Address == canonical {
			delete(a.earlyConnections, id)
		}
	}
	a.pendingCancels[addr] = cancelEntry{id: h.id, cancel: connCancel}
	a.lastError = ""
	a.mu.Unlock()

	device, err := h.service.Connect(connCtx, addr)

	a.mu.Lock()
	if entry, ok := a.pendingCancels[addr]; ok && entry.id == h.id {
		delete(a.pendingCancels, addr)
	}
	if err != nil {
		a.mu.Unlock()
		connCancel()
		h.finish()
		return Connection{}, err
	}
	if a.service != h.service || !a.running || a.closed || connCtx.Err() != nil {
		a.mu.Unlock()
		connCancel()
		h.finish()
		if connCtx.Err() != nil {
			return Connection{}, context.Canceled
		}
		return Connection{}, errNotRunning
	}
	connection := Connection{
		ID:       device.Id().String(),
		Address:  device.Address(),
		Incoming: false,
		Status:   statusConnecting,
	}
	if early, ok := a.earlyConnections[connection.ID]; ok {
		connection.Status = early.Status
		delete(a.earlyConnections, connection.ID)
	}
	a.tracker[device.Id()] = device
	a.connections[connection.ID] = connection
	if connection.Status == statusDisconnected {
		connCancel()
	} else {
		a.connCancels[connection.ID] = cancelEntry{id: h.id, cancel: connCancel}
	}
	a.mu.Unlock()
	h.finish()
	return connection, nil
}

func (a *App) CancelConnect(addr string) error {
	a.mu.Lock()
	if a.closed || a.service == nil || !a.running {
		a.mu.Unlock()
		return errNotRunning
	}
	canonical := addr
	if parsed, err := domain.CanonicalAddress(addr); err == nil {
		canonical = parsed
	}
	for _, key := range []string{addr, canonical} {
		if entry, ok := a.pendingCancels[key]; ok {
			entry.cancel()
			delete(a.pendingCancels, key)
		}
	}
	updated := false
	for id, connection := range a.connections {
		if connection.Address != canonical && connection.Address != addr {
			continue
		}
		if connection.Incoming || connection.Status != statusConnecting {
			continue
		}
		if entry, ok := a.connCancels[id]; ok {
			entry.cancel()
			delete(a.connCancels, id)
		}
		connection.Status = statusDisconnected
		a.connections[id] = connection
		updated = true
	}
	a.mu.Unlock()
	a.cancelOperation("connect:" + addr)
	if updated {
		a.publish()
	}
	return nil
}

func (a *App) resolveDevice(ctx context.Context, service *usecase.Usecase, raw string) (domain.Device, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return domain.Device{}, fmt.Errorf("устройство %q не найдено", raw)
	}
	a.mu.Lock()
	device, ok := a.tracker[id]
	repo := a.repo
	current := a.service == service
	a.mu.Unlock()
	if ok && current {
		return device, nil
	}
	if repo == nil {
		return domain.Device{}, fmt.Errorf("устройство %q не найдено", raw)
	}
	device, err = repo.GetDeviceByID(ctx, id)
	if err != nil {
		return domain.Device{}, fmt.Errorf("устройство %q не найдено: %w", raw, err)
	}
	return device, nil
}

func (a *App) Accept(id string) error {
	h, err := a.begin("decision:" + id)
	if err != nil {
		return err
	}
	defer h.finish()
	device, err := a.resolveDevice(h.ctx, h.service, id)
	if err != nil {
		return err
	}
	return h.service.Accept(h.ctx, device)
}

func (a *App) Reject(id string) error {
	h, err := a.begin("decision:" + id)
	if err != nil {
		return err
	}
	defer h.finish()
	device, err := a.resolveDevice(h.ctx, h.service, id)
	if err != nil {
		return err
	}
	if err := h.service.Reject(h.ctx, device); err != nil {
		return err
	}
	connectionID := device.Id().String()
	a.mu.Lock()
	if a.service == h.service {
		if connection, ok := a.connections[connectionID]; ok {
			connection.Status = statusDisconnected
			a.connections[connectionID] = connection
		}
		if entry, ok := a.connCancels[connectionID]; ok {
			entry.cancel()
			delete(a.connCancels, connectionID)
		}
	}
	a.mu.Unlock()
	return nil
}

func (a *App) Disconnect(id string) error {
	h, err := a.begin("disconnect:" + id)
	if err != nil {
		return err
	}
	defer h.finish()
	device, err := a.resolveDevice(h.ctx, h.service, id)
	if err != nil {
		return err
	}
	if err := h.service.Disconnect(h.ctx, device); err != nil {
		return err
	}
	connectionID := device.Id().String()
	a.mu.Lock()
	if a.service == h.service {
		if connection, ok := a.connections[connectionID]; ok {
			connection.Status = statusDisconnected
			a.connections[connectionID] = connection
		}
		if entry, ok := a.connCancels[connectionID]; ok {
			entry.cancel()
			delete(a.connCancels, connectionID)
		}
	}
	a.mu.Unlock()
	return nil
}

func (a *App) Send(id, text string) error {
	h, err := a.begin("send:" + id)
	if err != nil {
		return err
	}
	defer h.finish()
	device, err := a.resolveDevice(h.ctx, h.service, id)
	if err != nil {
		return err
	}
	if err := h.service.SendMessage(h.ctx, device, text); err != nil {
		return err
	}
	connectionID := device.Id().String()
	a.mu.Lock()
	if a.service == h.service {
		a.appendMessageLocked(connectionID, text, true)
	}
	a.mu.Unlock()
	return nil
}

// SaveSettings rolls back both networking and settings if binding or persistence
// fails. Saving unchanged network settings does not disconnect sessions.
func (a *App) SaveSettings(settings Settings) error {
	if err := settings.validate(); err != nil {
		return err
	}
	a.lifecycle.Lock()
	defer a.lifecycle.Unlock()

	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return errNotRunning
	}
	old := a.settings
	networkChanged := settings.TCPAddress != old.TCPAddress ||
		settings.UDPAddress != old.UDPAddress ||
		settings.BroadcastAddress != old.BroadcastAddress ||
		settings.SearchTimeout != old.SearchTimeout ||
		a.service == nil || !a.running
	a.mu.Unlock()

	if networkChanged {
		if stopErr := a.stop(); stopErr != nil {
			a.mu.Lock()
			a.settings = old
			a.mu.Unlock()
			err := stopErr
			if rollbackErr := a.start(); rollbackErr != nil {
				err = fmt.Errorf("%v; не удалось восстановить сеть: %w", err, rollbackErr)
			}
			a.mu.Lock()
			a.lastError = err.Error()
			a.mu.Unlock()
			a.publish()
			return err
		}
	}

	a.mu.Lock()
	a.settings = settings
	a.mu.Unlock()

	var err error
	if networkChanged {
		err = a.start()
	}
	if err == nil {
		err = saveSettings(a.path, settings)
	}
	if err != nil {
		if networkChanged {
			if stopErr := a.stop(); stopErr != nil {
				err = fmt.Errorf("%w; не удалось остановить сеть: %v", err, stopErr)
			}
		}
		a.mu.Lock()
		a.settings = old
		a.mu.Unlock()
		if networkChanged {
			if rollbackErr := a.start(); rollbackErr != nil {
				err = fmt.Errorf("%v; не удалось восстановить сеть: %w", err, rollbackErr)
			}
		}
		a.mu.Lock()
		a.lastError = err.Error()
		a.mu.Unlock()
		a.publish()
		return err
	}
	a.mu.Lock()
	a.initialized = true
	a.lastError = ""
	a.mu.Unlock()
	a.publish()
	return nil
}
