package usecase

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

type fakeMessaging struct {
	events      chan domain.Event
	done        chan struct{}
	once        sync.Once
	startErr    error
	connect     func(context.Context, string) uuid.UUID
	connections atomic.Int32
}

func newFakeMessaging() *fakeMessaging {
	return &fakeMessaging{events: make(chan domain.Event, 512), done: make(chan struct{})}
}
func (m *fakeMessaging) StartServer(context.Context) error { return m.startErr }
func (m *fakeMessaging) Events() <-chan domain.Event       { return m.events }
func (m *fakeMessaging) Connect(ctx context.Context, addr string) uuid.UUID {
	m.connections.Add(1)
	if m.connect != nil {
		return m.connect(ctx, addr)
	}
	return uuid.New()
}
func (m *fakeMessaging) Accept(_ context.Context, id uuid.UUID) error {
	m.events <- domain.NewEventEventConnectReady(id, "127.0.0.1:8080")
	return nil
}
func (m *fakeMessaging) Reject(_ context.Context, id uuid.UUID) error {
	m.events <- domain.NewEventConnectionClosed(id, "127.0.0.1:8080", domain.ErrRejected)
	return nil
}
func (m *fakeMessaging) Disconnect(_ context.Context, id uuid.UUID) error {
	m.events <- domain.NewEventConnectionClosed(id, "127.0.0.1:8080", nil)
	return nil
}
func (m *fakeMessaging) SendMessage(context.Context, uuid.UUID, string) error { return nil }
func (m *fakeMessaging) Stop(context.Context) error                           { m.once.Do(func() { close(m.done) }); return nil }

type fakeDiscovery struct {
	startErr  error
	searchErr error
	servers   map[string]string
}

func (d *fakeDiscovery) FindClient(ctx context.Context, ready chan<- error) error {
	ready <- d.startErr
	if d.startErr != nil {
		return d.startErr
	}
	<-ctx.Done()
	return ctx.Err()
}
func (d *fakeDiscovery) ReadInterfaces() ([]domain.InterfaceAddress, error) {
	return []domain.InterfaceAddress{{Name: "eth0", Network: &net.IPNet{IP: net.IPv4(192, 168, 1, 2), Mask: net.CIDRMask(24, 32)}}}, nil
}
func (d *fakeDiscovery) GetServers() map[string]string             { return d.servers }
func (d *fakeDiscovery) FindServers(context.Context, net.IP) error { return d.searchErr }

func startUsecase(t *testing.T, m *fakeMessaging, d *fakeDiscovery) *Usecase {
	t.Helper()
	u := NewUsecase(m, d, m.done)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := u.Stop(ctx); err != nil {
			t.Errorf("Stop: %v", err)
		}
	})
	if err := u.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	return u
}

func nextEvent(t *testing.T, u *Usecase, kind string) Event {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	for {
		select {
		case e, ok := <-u.Events():
			if !ok {
				t.Fatalf("events closed while waiting for %s", kind)
			}
			if e.Type == kind {
				return e
			}
		case <-ctx.Done():
			t.Fatalf("waiting for %s: %v", kind, ctx.Err())
		}
	}
}

func TestConnectEarlyReadyAndOperationLifetime(t *testing.T) {
	t.Parallel()
	m := newFakeMessaging()
	var sessionCtx context.Context
	id := uuid.New()
	m.connect = func(ctx context.Context, addr string) uuid.UUID {
		sessionCtx = ctx
		m.events <- domain.NewEventEventConnectReady(id, addr)
		return id
	}
	u := startUsecase(t, m, &fakeDiscovery{})
	ctx, cancel := context.WithCancel(t.Context())
	info, err := u.Connect(ctx, "127.0.0.1:8080")
	if err != nil || info.Status != StatusConnecting {
		t.Fatalf("Connect: %+v, %v", info, err)
	}
	cancel()
	e := nextEvent(t, u, EventConnectionReady)
	if e.Connection.ID != info.ID || sessionCtx.Err() != nil {
		t.Fatal("operation cancellation closed the session")
	}
	if err := u.SendMessage(t.Context(), info.ID, "hello"); err != nil {
		t.Fatal(err)
	}
	duplicate, err := u.Connect(t.Context(), info.Address)
	if err != nil || duplicate.ID != info.ID || m.connections.Load() != 1 {
		t.Fatal("duplicate created a new connection")
	}
	if err := u.Disconnect(info.ID); err != nil {
		t.Fatal(err)
	}
	nextEvent(t, u, EventConnectionClosed)
	if got := u.ListConnections(); len(got) != 1 || got[0].Status != StatusDisconnected {
		t.Fatalf("history: %+v", got)
	}
}

func TestCancelIgnoresLateReady(t *testing.T) {
	t.Parallel()
	m := newFakeMessaging()
	u := startUsecase(t, m, &fakeDiscovery{})
	info, err := u.Connect(t.Context(), "127.0.0.1:8080")
	if err != nil {
		t.Fatal(err)
	}
	if err := u.CancelConnect(info.Address); err != nil {
		t.Fatal(err)
	}
	nextEvent(t, u, EventConnectionClosed)
	id, _ := uuid.Parse(info.ID)
	m.events <- domain.NewEventEventConnectReady(id, info.Address)
	marker := uuid.New()
	m.events <- domain.NewEventConnectionRequested(marker, "127.0.0.1:9090")
	nextEvent(t, u, EventConnectionChanged)
	for _, c := range u.ListConnections() {
		if c.ID == info.ID && c.Status != StatusDisconnected {
			t.Fatal("late readiness resurrected canceled session")
		}
	}
}

func TestIncomingDecisionsAndSnapshots(t *testing.T) {
	t.Parallel()
	m := newFakeMessaging()
	u := startUsecase(t, m, &fakeDiscovery{})
	id := uuid.New()
	m.events <- domain.NewEventConnectionRequested(id, "127.0.0.1:8080")
	nextEvent(t, u, EventConnectionChanged)
	requests := u.ListPendingRequests()
	if len(requests) != 1 {
		t.Fatalf("requests: %+v", requests)
	}
	requests[0].Address = "mutated"
	if u.ListPendingRequests()[0].Address == "mutated" {
		t.Fatal("mutable requests snapshot")
	}
	if err := u.AcceptConnection(id.String()); err != nil {
		t.Fatal(err)
	}
	nextEvent(t, u, EventConnectionReady)
	if len(u.ListPendingRequests()) != 0 {
		t.Fatal("accepted request remains pending")
	}
	if err := u.RejectConnection(id.String()); !errors.Is(err, ErrInvalidConnectionState) {
		t.Fatalf("second decision: %v", err)
	}
	connections := u.ListConnections()
	connections[0].Status = "mutated"
	if u.ListConnections()[0].Status != StatusConnected {
		t.Fatal("mutable connections snapshot")
	}
	m.events <- domain.NewEventMessageReceived(id, "127.0.0.1:8080", "hello")
	if e := nextEvent(t, u, EventMessageReceived); e.Message != "hello" {
		t.Fatalf("message: %+v", e)
	}
}

func TestConnectTimeout(t *testing.T) {
	t.Parallel()
	m := newFakeMessaging()
	u := NewUsecase(m, &fakeDiscovery{}, m.done)
	u.connectTimeout = time.Millisecond
	if err := u.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer u.Stop(context.Background())
	if _, err := u.Connect(t.Context(), "127.0.0.1:8080"); err != nil {
		t.Fatal(err)
	}
	if e := nextEvent(t, u, EventConnectionClosed); e.Error != context.DeadlineExceeded.Error() {
		t.Fatalf("timeout: %+v", e)
	}
}

func TestStartupFailureAndRepeatedStop(t *testing.T) {
	for _, component := range []string{"tcp", "udp"} {
		t.Run(component, func(t *testing.T) {
			m, d := newFakeMessaging(), &fakeDiscovery{}
			want := errors.New("bind failed")
			if component == "tcp" {
				m.startErr = want
			} else {
				d.startErr = want
			}
			u := NewUsecase(m, d, m.done)
			if err := u.Start(t.Context()); !errors.Is(err, want) {
				t.Fatalf("Start: %v", err)
			}
			select {
			case <-m.done:
			default:
				t.Fatal("Start returned before partial startup was cleaned up")
			}
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			for range 2 {
				if err := u.Stop(ctx); err != nil {
					t.Fatal(err)
				}
			}
			if u.Running() {
				t.Fatal("running after startup failure")
			}
		})
	}
}

func TestStopWithoutStart(t *testing.T) {
	t.Parallel()
	m := newFakeMessaging()
	u := NewUsecase(m, &fakeDiscovery{}, m.done)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := u.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if err := u.Start(ctx); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("Start after Stop: %v", err)
	}
}

func TestSlowSubscriberDoesNotBlockStop(t *testing.T) {
	t.Parallel()
	m := newFakeMessaging()
	u := startUsecase(t, m, &fakeDiscovery{})
	for range 300 {
		m.events <- domain.NewEventConnectionRequested(uuid.New(), "127.0.0.1:8080")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := u.Stop(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestServerCompletionStopsSession(t *testing.T) {
	t.Parallel()
	m := newFakeMessaging()
	u := startUsecase(t, m, &fakeDiscovery{})
	m.once.Do(func() { close(m.done) })
	nextEvent(t, u, EventError)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := u.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if u.Running() || u.LastError() == "" {
		t.Fatal("unexpected server exit was not recorded")
	}
}

func TestDiscoveryUsesSenderAddressAndReturnsCopies(t *testing.T) {
	t.Parallel()
	m := newFakeMessaging()
	d := &fakeDiscovery{servers: map[string]string{
		"192.168.1.3": "MY_TCP_PORT:untrusted.example:8080",
		"192.168.1.2": "MY_TCP_PORT::9000",
		"192.168.1.4": "MY_TCP_PORT::0",
		"invalid":     "MY_TCP_PORT::9000",
	}}
	u := startUsecase(t, m, d)
	devices, err := u.DiscoverDevices(t.Context(), "127.0.0.1")
	if err != nil || len(devices) != 2 || devices[0].Address != "192.168.1.2:9000" || devices[1].Address != "192.168.1.3:8080" {
		t.Fatalf("devices: %+v, %v", devices, err)
	}
	devices[0].Address = "mutated"
	if u.ListDevices()[0].Address == "mutated" {
		t.Fatal("mutable device snapshot")
	}
	interfaces, err := u.ListInterfaces()
	if err != nil || interfaces[0].IP != "192.168.1.2" {
		t.Fatalf("interfaces: %+v, %v", interfaces, err)
	}
}

func TestInvalidInput(t *testing.T) {
	t.Parallel()
	m := newFakeMessaging()
	u := startUsecase(t, m, &fakeDiscovery{})
	for _, address := range []string{"missing-port", "127.0.0.1:0", "127.0.0.1:65536", ":8080", "bad host:8080"} {
		t.Run(address, func(t *testing.T) {
			if _, err := u.Connect(t.Context(), address); !errors.Is(err, ErrInvalidAddress) {
				t.Fatalf("Connect: %v", err)
			}
		})
	}
	if err := u.SendMessage(t.Context(), uuid.New().String(), "hello\nworld"); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("Send: %v", err)
	}
	if err := u.AcceptConnection("invalid"); !errors.Is(err, ErrInvalidConnectionState) {
		t.Fatalf("Accept: %v", err)
	}
}

func TestConcurrentConnectAndStop(t *testing.T) {
	t.Parallel()
	m := newFakeMessaging()
	u := startUsecase(t, m, &fakeDiscovery{})
	results := make(chan error, 32)
	for range cap(results) {
		go func() {
			_, err := u.Connect(t.Context(), "127.0.0.1:8080")
			results <- err
		}()
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := u.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	for range cap(results) {
		select {
		case err := <-results:
			if err != nil && !errors.Is(err, ErrNotRunning) && !errors.Is(err, context.Canceled) {
				t.Fatalf("Connect racing Stop: %v", err)
			}
		case <-ctx.Done():
			t.Fatal("Connect did not finish during Stop")
		}
	}
}

func TestParentCancellationIsNotServerFailure(t *testing.T) {
	t.Parallel()
	m := newFakeMessaging()
	u := NewUsecase(m, &fakeDiscovery{}, m.done)
	ctx, cancel := context.WithCancel(t.Context())
	if err := u.Start(ctx); err != nil {
		t.Fatal(err)
	}
	cancel()
	wait, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()
	select {
	case <-u.stopDone:
	case <-wait.Done():
		t.Fatal("parent cancellation did not stop usecase")
	}
	if err := u.LastError(); err != "" {
		t.Fatalf("ordinary cancellation reported as failure: %s", err)
	}
}
