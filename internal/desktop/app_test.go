package desktop

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func availableAddress(t *testing.T, network string) string {
	t.Helper()
	if network == "udp" {
		conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		return conn.LocalAddr().String()
	}
	conn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	return conn.Addr().String()
}

func newTestAppWithSettings(t *testing.T, settings Settings) *App {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := saveSettings(path, settings); err != nil {
		t.Fatal(err)
	}
	app := New(path, nil)
	t.Cleanup(app.Close)
	if state := app.Initialize(); !state.Running {
		t.Fatalf("app did not start: %s", state.Error)
	}
	return app
}

func newTestApp(t *testing.T) (*App, Settings) {
	t.Helper()
	settings := DefaultSettings()
	settings.TCPAddress = availableAddress(t, "tcp")
	settings.UDPAddress = availableAddress(t, "udp")
	settings.BroadcastAddress = settings.UDPAddress
	return newTestAppWithSettings(t, settings), settings
}

func waitFor(t *testing.T, timeout time.Duration, description string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		if condition() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", description)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestInitializeAndSnapshotMetadata(t *testing.T) {
	app, settings := newTestApp(t)
	state := app.Snapshot()
	hostname, _ := os.Hostname()
	if !state.Running {
		t.Fatalf("running = false, error = %q", state.Error)
	}
	if state.Generation == 0 {
		t.Fatal("generation was not incremented on start")
	}
	if state.Hostname != hostname {
		t.Fatalf("hostname = %q, want %q", state.Hostname, hostname)
	}
	if state.Platform != runtime.GOOS {
		t.Fatalf("platform = %q, want %q", state.Platform, runtime.GOOS)
	}
	if state.Settings != settings {
		t.Fatalf("settings = %+v, want %+v", state.Settings, settings)
	}
	if state.Interfaces == nil || state.Devices == nil || state.Connections == nil || state.Requests == nil || state.Messages == nil || state.Connecting == nil {
		t.Fatalf("state slices must be non-nil: %+v", state)
	}
	if len(state.Interfaces) == 0 {
		t.Fatal("interfaces should include at least loopback")
	}
	if state.Error != "" {
		t.Fatalf("unexpected error: %q", state.Error)
	}
	before := app.Snapshot()
	again := app.Initialize()
	if again.Generation != before.Generation || !again.Running {
		t.Fatalf("second Initialize restarted network: before=%+v after=%+v", before, again)
	}
}

func TestSettingsPersistWithoutUnnecessaryRestart(t *testing.T) {
	app, _ := newTestApp(t)
	before := app.Snapshot()
	if err := app.SaveSettings(before.Settings); err != nil {
		t.Fatal(err)
	}
	after := app.Snapshot()
	if !after.Running || after.Generation != before.Generation {
		t.Fatalf("unchanged settings restarted network: before=%+v after=%+v", before, after)
	}
	loaded, err := loadSettings(app.path)
	if err != nil || loaded != before.Settings {
		t.Fatalf("settings not persisted: %v %v", loaded, err)
	}
}

func TestSettingsChangeRestartsAndIncrementsGeneration(t *testing.T) {
	app, _ := newTestApp(t)
	before := app.Snapshot()
	next := before.Settings
	next.SearchTimeout = before.Settings.SearchTimeout + 1
	if err := app.SaveSettings(next); err != nil {
		t.Fatal(err)
	}
	after := app.Snapshot()
	if !after.Running {
		t.Fatalf("app not running after restart: %s", after.Error)
	}
	if after.Generation <= before.Generation {
		t.Fatalf("generation = %d, want > %d", after.Generation, before.Generation)
	}
	if after.Settings != next {
		t.Fatalf("settings = %+v, want %+v", after.Settings, next)
	}
	if after.Error != "" {
		t.Fatalf("unexpected error: %q", after.Error)
	}
	loaded, err := loadSettings(app.path)
	if err != nil || loaded != next {
		t.Fatalf("settings not persisted: %v %v", loaded, err)
	}
}

func TestInvalidSettingsAreRejected(t *testing.T) {
	app, _ := newTestApp(t)
	before := app.Snapshot()

	invalidTimeout := before.Settings
	invalidTimeout.SearchTimeout = 0
	if err := app.SaveSettings(invalidTimeout); err == nil {
		t.Fatal("expected timeout validation error")
	}
	invalidAddress := before.Settings
	invalidAddress.TCPAddress = "localhost:8080"
	if err := app.SaveSettings(invalidAddress); err == nil {
		t.Fatal("expected address validation error")
	}
	after := app.Snapshot()
	if !after.Running || after.Generation != before.Generation || after.Settings != before.Settings {
		t.Fatalf("invalid settings changed state: before=%+v after=%+v", before, after)
	}
}

func TestSettingsRollbackAfterBindFailure(t *testing.T) {
	app, _ := newTestApp(t)
	before := app.Snapshot()
	blocked, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer blocked.Close()
	settings := before.Settings
	settings.TCPAddress = blocked.Addr().String()
	if err := app.SaveSettings(settings); err == nil {
		t.Fatal("expected bind error")
	}
	state := app.Snapshot()
	if !state.Running || state.Settings != before.Settings {
		t.Fatalf("rollback failed: %+v", state)
	}
	saved, err := loadSettings(app.path)
	if err != nil || saved != before.Settings {
		t.Fatal("failed settings were persisted")
	}
}

func TestCancelSearchAndClose(t *testing.T) {
	app, _ := newTestApp(t)
	done := make(chan error, 1)
	go func() { done <- app.Discover("127.0.0.1") }()
	waitFor(t, 2*time.Second, "search to start", func() bool {
		return app.Snapshot().Searching
	})
	app.CancelSearch()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("search not canceled")
	}
	app.Close()
	app.Close()
	if state := app.Snapshot(); state.Running || state.Searching {
		t.Fatalf("app still running: %+v", state)
	}
	if err := app.Discover("127.0.0.1"); err == nil {
		t.Fatal("operation allowed after shutdown")
	}
}

func TestMessageSnapshotIsIndependent(t *testing.T) {
	app, _ := newTestApp(t)
	app.mu.Lock()
	app.appendMessageLocked("1", "hello", true)
	app.mu.Unlock()
	state := app.Snapshot()
	state.Messages[0].Text = "changed"
	if app.Snapshot().Messages[0].Text != "hello" {
		t.Fatal("mutable message snapshot")
	}
}

func TestTwoAppsDiscoverAcceptExchangeAndDisconnect(t *testing.T) {
	settingsA := Settings{
		TCPAddress:    availableAddress(t, "tcp"),
		UDPAddress:    availableAddress(t, "udp"),
		SearchTimeout: 1,
	}
	settingsB := Settings{
		TCPAddress:    availableAddress(t, "tcp"),
		UDPAddress:    availableAddress(t, "udp"),
		SearchTimeout: 1,
	}
	settingsA.BroadcastAddress = settingsB.UDPAddress
	settingsB.BroadcastAddress = settingsA.UDPAddress

	appA := newTestAppWithSettings(t, settingsA)
	appB := newTestAppWithSettings(t, settingsB)

	if err := appA.Discover("127.0.0.1"); err != nil {
		t.Fatalf("Discover: %v", err)
	}
	discovered := appA.Snapshot().Devices
	if len(discovered) != 1 || discovered[0].Address != settingsB.TCPAddress {
		t.Fatalf("discovered devices = %+v, want peer at %s", discovered, settingsB.TCPAddress)
	}
	if discovered[0].IP != "127.0.0.1" {
		t.Fatalf("discovered device IP = %q, want 127.0.0.1", discovered[0].IP)
	}
	if discovered[0].ID == "" {
		t.Fatal("discovered device has empty ID")
	}

	connection, err := appA.Connect(settingsB.TCPAddress)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if connection.Status != statusConnecting || connection.Incoming {
		t.Fatalf("Connect returned %+v, want outgoing connecting connection", connection)
	}
	if !slices.Contains(appA.Snapshot().Connecting, settingsB.TCPAddress) {
		t.Fatalf("connecting list does not contain %s", settingsB.TCPAddress)
	}

	var request ConnectionRequest
	waitFor(t, 2*time.Second, "incoming request", func() bool {
		requests := appB.Snapshot().Requests
		if len(requests) == 1 {
			request = requests[0]
			return true
		}
		return false
	})

	if err := appB.Accept(request.ID); err != nil {
		t.Fatalf("Accept: %v", err)
	}
	waitFor(t, 2*time.Second, "connections to be ready", func() bool {
		stateA := appA.Snapshot()
		stateB := appB.Snapshot()
		return connectionStatus(stateA.Connections, connection.ID) == statusConnected &&
			connectionStatus(stateB.Connections, request.ID) == statusConnected &&
			len(stateB.Requests) == 0
	})

	if err := appA.Send(connection.ID, "привет"); err != nil {
		t.Fatalf("Send from A: %v", err)
	}
	waitFor(t, 2*time.Second, "message on B", func() bool {
		for _, message := range appB.Snapshot().Messages {
			if message.ConnectionID == request.ID && !message.Outgoing && strings.TrimSpace(message.Text) == "привет" {
				return true
			}
		}
		return false
	})
	stateA := appA.Snapshot()
	if !hasMessage(stateA.Messages, connection.ID, "привет", true) {
		t.Fatalf("outgoing message missing on A: %+v", stateA.Messages)
	}

	if err := appB.Send(request.ID, "ответ"); err != nil {
		t.Fatalf("Send from B: %v", err)
	}
	waitFor(t, 2*time.Second, "message on A", func() bool {
		for _, message := range appA.Snapshot().Messages {
			if message.ConnectionID == connection.ID && !message.Outgoing && strings.TrimSpace(message.Text) == "ответ" {
				return true
			}
		}
		return false
	})
	if !hasMessage(appB.Snapshot().Messages, request.ID, "ответ", true) {
		t.Fatal("outgoing reply missing on B")
	}

	if err := appA.Disconnect(connection.ID); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
	waitFor(t, 2*time.Second, "connections to close", func() bool {
		return connectionStatus(appA.Snapshot().Connections, connection.ID) == statusDisconnected &&
			connectionStatus(appB.Snapshot().Connections, request.ID) == statusDisconnected
	})
}

func TestCancelConnectClosesPendingRequest(t *testing.T) {
	settingsA := Settings{
		TCPAddress:    availableAddress(t, "tcp"),
		UDPAddress:    availableAddress(t, "udp"),
		SearchTimeout: 1,
	}
	settingsB := Settings{
		TCPAddress:    availableAddress(t, "tcp"),
		UDPAddress:    availableAddress(t, "udp"),
		SearchTimeout: 1,
	}
	settingsA.BroadcastAddress = settingsB.UDPAddress
	settingsB.BroadcastAddress = settingsA.UDPAddress

	appA := newTestAppWithSettings(t, settingsA)
	appB := newTestAppWithSettings(t, settingsB)

	connection, err := appA.Connect(settingsB.TCPAddress)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	waitFor(t, 2*time.Second, "incoming request", func() bool {
		return len(appB.Snapshot().Requests) == 1
	})
	if err := appA.CancelConnect(settingsB.TCPAddress); err != nil {
		t.Fatalf("CancelConnect: %v", err)
	}
	waitFor(t, 2*time.Second, "request cancellation", func() bool {
		stateA := appA.Snapshot()
		stateB := appB.Snapshot()
		return connectionStatus(stateA.Connections, connection.ID) == statusDisconnected &&
			len(stateA.Connecting) == 0 &&
			len(stateB.Requests) == 0
	})
}

func connectionStatus(connections []Connection, id string) string {
	for _, connection := range connections {
		if connection.ID == id {
			return connection.Status
		}
	}
	return ""
}

func hasMessage(messages []Message, connectionID, text string, outgoing bool) bool {
	for _, message := range messages {
		if message.ConnectionID == connectionID && message.Outgoing == outgoing && strings.TrimSpace(message.Text) == text {
			return true
		}
	}
	return false
}
