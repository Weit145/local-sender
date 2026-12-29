package usecase

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
	"github.com/Weit145/local-sender/internal/usecase/port"
)

var (
	_ port.Messager   = (*fakeMessager)(nil)
	_ port.Discover   = (*fakeDiscover)(nil)
	_ port.Repository = (*fakeRepository)(nil)
)

type fakeMessager struct {
	events chan domain.Event

	startServerErr   error
	startServerCalls int
	startServerCtx   context.Context

	connectErr    error
	connectCalls  int
	connectDevice domain.Device

	sendErr     error
	sendCalls   int
	sendDevice  domain.Device
	sendText    string
	sendMessage domain.Message

	acceptErr    error
	acceptCalls  int
	acceptDevice domain.Device

	rejectErr    error
	rejectCalls  int
	rejectDevice domain.Device

	disconnectErr    error
	disconnectCalls  int
	disconnectDevice domain.Device

	stopErr   error
	stopCalls int
	stopCtx   context.Context
}

func newFakeMessager() *fakeMessager {
	return &fakeMessager{events: make(chan domain.Event, 8)}
}

func (m *fakeMessager) StartServer(ctx context.Context) error {
	m.startServerCalls++
	m.startServerCtx = ctx
	return m.startServerErr
}

func (m *fakeMessager) Events() <-chan domain.Event { return m.events }

func (m *fakeMessager) Connect(_ context.Context, device domain.Device) error {
	m.connectCalls++
	m.connectDevice = device
	return m.connectErr
}

func (m *fakeMessager) SendMessage(_ context.Context, device domain.Device, msg domain.Message) error {
	m.sendCalls++
	m.sendDevice = device
	m.sendText = msg.Text()
	m.sendMessage = msg
	return m.sendErr
}

func (m *fakeMessager) Accept(_ context.Context, device domain.Device) error {
	m.acceptCalls++
	m.acceptDevice = device
	return m.acceptErr
}

func (m *fakeMessager) Reject(_ context.Context, device domain.Device) error {
	m.rejectCalls++
	m.rejectDevice = device
	return m.rejectErr
}

func (m *fakeMessager) Disconnect(_ context.Context, device domain.Device) error {
	m.disconnectCalls++
	m.disconnectDevice = device
	return m.disconnectErr
}

func (m *fakeMessager) Stop(ctx context.Context) error {
	m.stopCalls++
	m.stopCtx = ctx
	return m.stopErr
}

type fakeDiscover struct {
	servers map[uuid.UUID]string

	findServersErr   error
	findServersCalls int
	findServersCtx   context.Context
	findServersIP    net.IP

	interfaces          []domain.InterfaceAddress
	readInterfacesErr   error
	readInterfacesCalls int

	findClientErr     error
	findClientCalls   int
	findClientCtx     context.Context
	findClientHang    bool
	findClientStarted chan struct{}
}

func (d *fakeDiscover) GetServers() map[uuid.UUID]string { return d.servers }

func (d *fakeDiscover) FindServers(ctx context.Context, ip net.IP) error {
	d.findServersCalls++
	d.findServersCtx = ctx
	d.findServersIP = ip
	return d.findServersErr
}

func (d *fakeDiscover) ReadInterfaces() ([]domain.InterfaceAddress, error) {
	d.readInterfacesCalls++
	return d.interfaces, d.readInterfacesErr
}

func (d *fakeDiscover) FindClient(ctx context.Context, ready chan<- error) error {
	d.findClientCalls++
	d.findClientCtx = ctx
	if d.findClientStarted != nil {
		close(d.findClientStarted)
	}
	if d.findClientErr != nil {
		ready <- d.findClientErr
		return d.findClientErr
	}
	if d.findClientHang {
		<-ctx.Done()
		return ctx.Err()
	}
	ready <- nil
	<-ctx.Done()
	return ctx.Err()
}

type fakeRepository struct {
	devices          map[string]domain.Device
	createdDevices   []domain.Device
	messages         []domain.Message
	getByAddrErr     error
	createDeviceErr  error
	createMessageErr error
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{devices: make(map[string]domain.Device)}
}

func (r *fakeRepository) CreateNewDevice(_ context.Context, device domain.Device) error {
	if r.createDeviceErr != nil {
		return r.createDeviceErr
	}
	r.devices[device.Address()] = device
	r.createdDevices = append(r.createdDevices, device)
	return nil
}

func (r *fakeRepository) GetDeviceByID(_ context.Context, id uuid.UUID) (domain.Device, error) {
	for _, d := range r.devices {
		if d.Id() == id {
			return d, nil
		}
	}
	return domain.Device{}, sql.ErrNoRows
}

func (r *fakeRepository) GetDeviceByAddr(_ context.Context, addr string) (domain.Device, error) {
	if r.getByAddrErr != nil {
		return domain.Device{}, r.getByAddrErr
	}
	if d, ok := r.devices[addr]; ok {
		return d, nil
	}
	return domain.Device{}, sql.ErrNoRows
}

func (r *fakeRepository) GetDevices(_ context.Context) ([]domain.Device, error) {
	result := make([]domain.Device, 0, len(r.devices))
	for _, d := range r.devices {
		result = append(result, d)
	}
	return result, nil
}

func (r *fakeRepository) CreateMessage(_ context.Context, msg domain.Message) error {
	if r.createMessageErr != nil {
		return r.createMessageErr
	}
	r.messages = append(r.messages, msg)
	return nil
}

func (r *fakeRepository) GetMessage(_ context.Context, _ uuid.UUID) (domain.Message, error) {
	return domain.Message{}, sql.ErrNoRows
}

func (r *fakeRepository) GetMessages(_ context.Context, _ uuid.UUID) ([]domain.Message, error) {
	return nil, nil
}

func newTestUsecase() (*Usecase, *fakeMessager, *fakeDiscover, *fakeRepository) {
	m := newFakeMessager()
	d := &fakeDiscover{}
	repo := newFakeRepository()
	return NewUsecase(m, d, repo), m, d, repo
}

func TestConnect(t *testing.T) {
	t.Parallel()

	valid := []struct {
		name    string
		address string
		want    string
	}{
		{name: "ipv4", address: "192.168.1.10:8080", want: "192.168.1.10:8080"},
		{name: "hostname", address: "localhost:9090", want: "localhost:9090"},
		{name: "trims spaces and normalizes host", address: "  Example.COM.:8080  ", want: "example.com:8080"},
		{name: "unmaps ipv4 in ipv6 notation", address: "[::ffff:192.0.2.1]:80", want: "192.0.2.1:80"},
		{name: "ipv6", address: "[::1]:9000", want: "[::1]:9000"},
	}

	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u, m, _, repo := newTestUsecase()

			device, err := u.Connect(t.Context(), tt.address)
			if err != nil {
				t.Fatalf("Connect(%q): %v", tt.address, err)
			}
			if m.connectCalls != 1 {
				t.Fatalf("con.Connect calls = %d, want 1", m.connectCalls)
			}
			if got := m.connectDevice.Address(); got != tt.want {
				t.Errorf("con.Connect address = %q, want %q", got, tt.want)
			}
			if m.connectDevice.Id() == uuid.Nil() {
				t.Error("con.Connect device id is nil")
			}
			if device.Id() != m.connectDevice.Id() {
				t.Errorf("returned device id = %v, want %v", device.Id(), m.connectDevice.Id())
			}
			if device.Address() != m.connectDevice.Address() {
				t.Errorf("returned device address = %q, want %q", device.Address(), m.connectDevice.Address())
			}
			if len(repo.createdDevices) != 1 {
				t.Fatalf("repo.CreateNewDevice calls = %d, want 1", len(repo.createdDevices))
			}
			created := repo.createdDevices[0]
			if created.Id() != device.Id() || created.Address() != tt.want {
				t.Errorf("created device = (%v, %q), want (%v, %q)", created.Id(), created.Address(), device.Id(), tt.want)
			}
		})
	}

	invalid := []struct {
		name    string
		address string
	}{
		{name: "empty", address: ""},
		{name: "missing port", address: "192.168.1.10"},
		{name: "empty host", address: ":8080"},
		{name: "zero port", address: "192.168.1.10:0"},
		{name: "port too large", address: "192.168.1.10:65536"},
		{name: "negative port", address: "192.168.1.10:-1"},
		{name: "non-numeric port", address: "192.168.1.10:abc"},
		{name: "space in host", address: "bad host:8080"},
		{name: "leading hyphen", address: "-bad.example:8080"},
		{name: "trailing hyphen", address: "bad-.example:8080"},
		{name: "invalid character", address: "exa_mple.com:8080"},
		{name: "empty label", address: "a..b:8080"},
		{name: "label too long", address: strings.Repeat("a", 64) + ".com:8080"},
	}

	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u, m, _, repo := newTestUsecase()

			device, err := u.Connect(t.Context(), tt.address)
			if !errors.Is(err, domain.ErrInvalidAddress) {
				t.Fatalf("Connect(%q) error = %v, want %v", tt.address, err, domain.ErrInvalidAddress)
			}
			if m.connectCalls != 0 {
				t.Errorf("con.Connect calls = %d, want 0", m.connectCalls)
			}
			if len(repo.createdDevices) != 0 {
				t.Errorf("repo.CreateNewDevice calls = %d, want 0", len(repo.createdDevices))
			}
			if device.Id() != uuid.Nil() || device.Address() != "" {
				t.Errorf("returned device = (%v, %q), want zero value", device.Id(), device.Address())
			}
		})
	}

	t.Run("reuses known device", func(t *testing.T) {
		t.Parallel()
		u, m, _, repo := newTestUsecase()
		existing := domain.NewDevice(uuid.MustParse("11111111-1111-1111-1111-111111111111"), "192.168.1.10:8080")
		repo.devices[existing.Address()] = existing

		device, err := u.Connect(t.Context(), "192.168.1.10:8080")
		if err != nil {
			t.Fatalf("Connect: %v", err)
		}
		if len(repo.createdDevices) != 0 {
			t.Errorf("repo.CreateNewDevice calls = %d, want 0", len(repo.createdDevices))
		}
		if m.connectCalls != 1 {
			t.Fatalf("con.Connect calls = %d, want 1", m.connectCalls)
		}
		if m.connectDevice.Id() != existing.Id() || m.connectDevice.Address() != existing.Address() {
			t.Errorf("con.Connect device = (%v, %q), want (%v, %q)", m.connectDevice.Id(), m.connectDevice.Address(), existing.Id(), existing.Address())
		}
		if device.Id() != existing.Id() || device.Address() != existing.Address() {
			t.Errorf("returned device = (%v, %q), want (%v, %q)", device.Id(), device.Address(), existing.Id(), existing.Address())
		}
	})

	t.Run("propagates repository lookup error", func(t *testing.T) {
		t.Parallel()
		u, m, _, repo := newTestUsecase()
		errBoom := errors.New("db down")
		repo.getByAddrErr = errBoom

		device, err := u.Connect(t.Context(), "192.168.1.10:8080")
		if !errors.Is(err, errBoom) {
			t.Fatalf("Connect error = %v, want %v", err, errBoom)
		}
		if m.connectCalls != 0 {
			t.Errorf("con.Connect calls = %d, want 0", m.connectCalls)
		}
		if len(repo.createdDevices) != 0 {
			t.Errorf("repo.CreateNewDevice calls = %d, want 0", len(repo.createdDevices))
		}
		if device.Id() != uuid.Nil() || device.Address() != "" {
			t.Errorf("returned device = (%v, %q), want zero value", device.Id(), device.Address())
		}
	})

	t.Run("propagates create device error", func(t *testing.T) {
		t.Parallel()
		u, m, _, repo := newTestUsecase()
		errBoom := errors.New("insert failed")
		repo.createDeviceErr = errBoom

		device, err := u.Connect(t.Context(), "192.168.1.10:8080")
		if !errors.Is(err, errBoom) {
			t.Fatalf("Connect error = %v, want %v", err, errBoom)
		}
		if m.connectCalls != 0 {
			t.Errorf("con.Connect calls = %d, want 0", m.connectCalls)
		}
		if device.Id() != uuid.Nil() || device.Address() != "" {
			t.Errorf("returned device = (%v, %q), want zero value", device.Id(), device.Address())
		}
	})

	t.Run("propagates connect error", func(t *testing.T) {
		t.Parallel()
		u, m, _, repo := newTestUsecase()
		errBoom := errors.New("connect failed")
		m.connectErr = errBoom

		device, err := u.Connect(t.Context(), "192.168.1.10:8080")
		if !errors.Is(err, errBoom) {
			t.Fatalf("Connect error = %v, want %v", err, errBoom)
		}
		if device.Id() != uuid.Nil() || device.Address() != "" {
			t.Errorf("returned device = (%v, %q), want zero value", device.Id(), device.Address())
		}
		if m.connectCalls != 1 {
			t.Errorf("con.Connect calls = %d, want 1", m.connectCalls)
		}
		if len(repo.createdDevices) != 1 {
			t.Fatalf("repo.CreateNewDevice calls = %d, want 1", len(repo.createdDevices))
		}
		saved, ok := repo.devices["192.168.1.10:8080"]
		if !ok {
			t.Fatal("device was not persisted before failed con.Connect")
		}
		if saved.Id() == uuid.Nil() || saved.Address() != "192.168.1.10:8080" {
			t.Errorf("persisted device = (%v, %q), want non-nil id at 192.168.1.10:8080", saved.Id(), saved.Address())
		}
	})
}

func TestSendMessage(t *testing.T) {
	t.Parallel()

	device := domain.NewDevice(uuid.New(), "192.168.1.10:8080")

	invalid := []struct {
		name string
		text string
	}{
		{name: "empty", text: ""},
		{name: "whitespace only", text: "   \t  "},
		{name: "blank lines", text: "\r\n \n"},
	}

	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u, m, _, repo := newTestUsecase()

			err := u.SendMessage(t.Context(), device, tt.text)
			if !errors.Is(err, domain.ErrInvalidMessage) {
				t.Fatalf("SendMessage(%q) error = %v, want %v", tt.text, err, domain.ErrInvalidMessage)
			}
			if m.sendCalls != 0 {
				t.Errorf("con.SendMessage calls = %d, want 0", m.sendCalls)
			}
			if len(repo.messages) != 0 {
				t.Errorf("repo.CreateMessage calls = %d, want 0", len(repo.messages))
			}
		})
	}

	t.Run("delegates valid message", func(t *testing.T) {
		t.Parallel()
		u, m, _, repo := newTestUsecase()

		if err := u.SendMessage(t.Context(), device, "привет, мир"); err != nil {
			t.Fatalf("SendMessage: %v", err)
		}
		if m.sendCalls != 1 {
			t.Fatalf("con.SendMessage calls = %d, want 1", m.sendCalls)
		}
		if m.sendDevice.Id() != device.Id() || m.sendDevice.Address() != device.Address() {
			t.Errorf("con.SendMessage device = (%v, %q), want (%v, %q)", m.sendDevice.Id(), m.sendDevice.Address(), device.Id(), device.Address())
		}
		if m.sendText != "привет, мир" {
			t.Errorf("con.SendMessage text = %q, want %q", m.sendText, "привет, мир")
		}
		if len(repo.messages) != 1 {
			t.Fatalf("repo.CreateMessage calls = %d, want 1", len(repo.messages))
		}
		msg := repo.messages[0]
		if !msg.Outgoing() {
			t.Error("saved message outgoing = false, want true")
		}
		if msg.Text() != "привет, мир" {
			t.Errorf("saved message text = %q, want %q", msg.Text(), "привет, мир")
		}
		msgDevice := msg.Device()
		if msgDevice.Id() != device.Id() {
			t.Errorf("saved message device id = %v, want %v", msgDevice.Id(), device.Id())
		}
	})

	t.Run("propagates send error without saving", func(t *testing.T) {
		t.Parallel()
		u, m, _, repo := newTestUsecase()
		errBoom := errors.New("send failed")
		m.sendErr = errBoom

		if err := u.SendMessage(t.Context(), device, "hello"); !errors.Is(err, errBoom) {
			t.Fatalf("SendMessage error = %v, want %v", err, errBoom)
		}
		if len(repo.messages) != 0 {
			t.Errorf("repo.CreateMessage calls = %d, want 0", len(repo.messages))
		}
	})

	t.Run("propagates repository create error", func(t *testing.T) {
		t.Parallel()
		u, m, _, repo := newTestUsecase()
		errBoom := errors.New("db down")
		repo.createMessageErr = errBoom

		if err := u.SendMessage(t.Context(), device, "hello"); !errors.Is(err, errBoom) {
			t.Fatalf("SendMessage error = %v, want %v", err, errBoom)
		}
		if m.sendCalls != 1 {
			t.Errorf("con.SendMessage calls = %d, want 1", m.sendCalls)
		}
		if len(repo.messages) != 0 {
			t.Errorf("repo.CreateMessage calls = %d, want 0", len(repo.messages))
		}
	})
}

func TestSendFile(t *testing.T) {
	t.Parallel()
	device := domain.NewDevice(uuid.New(), "192.168.1.10:8080")

	t.Run("rejects invalid name and too large data", func(t *testing.T) {
		t.Parallel()
		u, m, _, repo := newTestUsecase()
		if err := u.SendFile(t.Context(), device, "../evil", []byte("x")); !errors.Is(err, domain.ErrInvalidAttachment) {
			t.Fatalf("invalid name error = %v, want %v", err, domain.ErrInvalidAttachment)
		}
		if err := u.SendFile(t.Context(), device, "big.bin", make([]byte, domain.MaxAttachmentSize+1)); !errors.Is(err, domain.ErrAttachmentTooLarge) {
			t.Fatalf("oversized error = %v, want %v", err, domain.ErrAttachmentTooLarge)
		}
		if m.sendCalls != 0 || len(repo.messages) != 0 {
			t.Fatalf("send calls = %d, messages = %d; want 0", m.sendCalls, len(repo.messages))
		}
	})

	t.Run("sends and saves attachment", func(t *testing.T) {
		t.Parallel()
		u, m, _, repo := newTestUsecase()
		data := []byte{0, 1, 2, 255}
		if err := u.SendFile(t.Context(), device, "photo.png", data); err != nil {
			t.Fatalf("SendFile: %v", err)
		}
		if m.sendCalls != 1 {
			t.Fatalf("con.SendMessage calls = %d, want 1", m.sendCalls)
		}
		attachment, ok := m.sendMessage.Attachment()
		if !ok || attachment.Name() != "photo.png" || !bytes.Equal(attachment.Data(), data) {
			t.Fatalf("sent attachment = %+v, %v", attachment, ok)
		}
		if m.sendMessage.Text() != "photo.png" {
			t.Fatalf("sent message text = %q, want file name", m.sendMessage.Text())
		}
		if len(repo.messages) != 1 || repo.messages[0].Text() != "photo.png" {
			t.Fatalf("saved messages = %+v", repo.messages)
		}
	})

	t.Run("does not save when send fails", func(t *testing.T) {
		t.Parallel()
		u, m, _, repo := newTestUsecase()
		errBoom := errors.New("send failed")
		m.sendErr = errBoom
		if err := u.SendFile(t.Context(), device, "file.bin", []byte("x")); !errors.Is(err, errBoom) {
			t.Fatalf("SendFile error = %v, want %v", err, errBoom)
		}
		if len(repo.messages) != 0 {
			t.Fatalf("repo messages = %d, want 0", len(repo.messages))
		}
	})
}

func TestConnectionActions(t *testing.T) {
	t.Parallel()

	actions := []struct {
		name      string
		setErr    func(*fakeMessager, error)
		call      func(*Usecase, context.Context, domain.Device) error
		callCount func(*fakeMessager) int
		captured  func(*fakeMessager) domain.Device
	}{
		{
			name:      "Accept",
			setErr:    func(m *fakeMessager, err error) { m.acceptErr = err },
			call:      func(u *Usecase, ctx context.Context, d domain.Device) error { return u.Accept(ctx, d) },
			callCount: func(m *fakeMessager) int { return m.acceptCalls },
			captured:  func(m *fakeMessager) domain.Device { return m.acceptDevice },
		},
		{
			name:      "Reject",
			setErr:    func(m *fakeMessager, err error) { m.rejectErr = err },
			call:      func(u *Usecase, ctx context.Context, d domain.Device) error { return u.Reject(ctx, d) },
			callCount: func(m *fakeMessager) int { return m.rejectCalls },
			captured:  func(m *fakeMessager) domain.Device { return m.rejectDevice },
		},
		{
			name:      "Disconnect",
			setErr:    func(m *fakeMessager, err error) { m.disconnectErr = err },
			call:      func(u *Usecase, ctx context.Context, d domain.Device) error { return u.Disconnect(ctx, d) },
			callCount: func(m *fakeMessager) int { return m.disconnectCalls },
			captured:  func(m *fakeMessager) domain.Device { return m.disconnectDevice },
		},
	}

	for _, action := range actions {
		t.Run(action.name, func(t *testing.T) {
			t.Parallel()

			t.Run("delegates device", func(t *testing.T) {
				t.Parallel()
				u, m, _, _ := newTestUsecase()
				device := domain.NewDevice(uuid.New(), "192.168.1.10:8080")

				if err := action.call(u, t.Context(), device); err != nil {
					t.Fatalf("%s: %v", action.name, err)
				}
				if got := action.callCount(m); got != 1 {
					t.Fatalf("con.%s calls = %d, want 1", action.name, got)
				}
				captured := action.captured(m)
				if captured.Id() != device.Id() || captured.Address() != device.Address() {
					t.Errorf("con.%s device = (%v, %q), want (%v, %q)", action.name, captured.Id(), captured.Address(), device.Id(), device.Address())
				}
			})

			t.Run("propagates error", func(t *testing.T) {
				t.Parallel()
				u, m, _, _ := newTestUsecase()
				device := domain.NewDevice(uuid.New(), "192.168.1.10:8080")
				errBoom := errors.New("action failed")
				action.setErr(m, errBoom)

				if err := action.call(u, t.Context(), device); !errors.Is(err, errBoom) {
					t.Fatalf("%s error = %v, want %v", action.name, err, errBoom)
				}
				if got := action.callCount(m); got != 1 {
					t.Errorf("con.%s calls = %d, want 1", action.name, got)
				}
			})
		})
	}
}

func TestDiscover(t *testing.T) {
	t.Parallel()

	invalid := []string{"not-an-ip", "::1", "", "2001:db8::1"}
	for _, localIP := range invalid {
		t.Run("invalid ip "+localIP, func(t *testing.T) {
			t.Parallel()
			u, _, d, _ := newTestUsecase()

			devices, err := u.Discover(t.Context(), localIP)
			if !errors.Is(err, domain.ErrInvalidAddress) {
				t.Fatalf("Discover(%q) error = %v, want %v", localIP, err, domain.ErrInvalidAddress)
			}
			if devices != nil {
				t.Errorf("Discover(%q) devices = %v, want nil", localIP, devices)
			}
			if d.findServersCalls != 0 {
				t.Errorf("disc.FindServers calls = %d, want 0", d.findServersCalls)
			}
		})
	}

	t.Run("returns filtered and sorted servers", func(t *testing.T) {
		t.Parallel()
		u, _, d, _ := newTestUsecase()
		idA := uuid.MustParse("00000000-0000-0000-0000-00000000000a")
		idB := uuid.MustParse("00000000-0000-0000-0000-00000000000b")
		idC := uuid.MustParse("00000000-0000-0000-0000-00000000000c")
		idD := uuid.MustParse("00000000-0000-0000-0000-00000000000d")
		idE := uuid.MustParse("00000000-0000-0000-0000-00000000000e")
		idF := uuid.MustParse("00000000-0000-0000-0000-00000000000f")
		idG := uuid.MustParse("00000000-0000-0000-0000-000000000010")
		idH := uuid.MustParse("00000000-0000-0000-0000-000000000011")
		d.servers = map[uuid.UUID]string{
			idA: "192.168.1.2:9000",
			idB: "10.0.0.1:8000",
			idC: "0.0.0.0:7000",
			idD: ":9000",
			idE: "bad",
			idF: "224.0.0.1:9000",
			idG: "LOCALHOST:9000",
			idH: "10.0.0.2:0",
		}

		devices, err := u.Discover(t.Context(), "192.168.1.5")
		if err != nil {
			t.Fatalf("Discover: %v", err)
		}
		if d.findServersCalls != 1 {
			t.Fatalf("disc.FindServers calls = %d, want 1", d.findServersCalls)
		}
		if d.findServersIP == nil || d.findServersIP.String() != "192.168.1.5" {
			t.Errorf("disc.FindServers ip = %v, want 192.168.1.5", d.findServersIP)
		}
		want := []struct {
			id      uuid.UUID
			address string
		}{
			{id: idB, address: "10.0.0.1:8000"},
			{id: idA, address: "192.168.1.2:9000"},
			{id: idG, address: "localhost:9000"},
		}
		if len(devices) != len(want) {
			t.Fatalf("Discover returned %d devices, want %d: %+v", len(devices), len(want), devices)
		}
		for i, w := range want {
			if devices[i].Id() != w.id {
				t.Errorf("devices[%d].Id() = %v, want %v", i, devices[i].Id(), w.id)
			}
			if devices[i].Address() != w.address {
				t.Errorf("devices[%d].Address() = %q, want %q", i, devices[i].Address(), w.address)
			}
		}
	})

	t.Run("propagates find servers error", func(t *testing.T) {
		t.Parallel()
		u, _, d, _ := newTestUsecase()
		errBoom := errors.New("discovery failed")
		d.findServersErr = errBoom
		d.servers = map[uuid.UUID]string{uuid.New(): "192.168.1.2:9000"}

		devices, err := u.Discover(t.Context(), "192.168.1.5")
		if !errors.Is(err, errBoom) {
			t.Fatalf("Discover error = %v, want %v", err, errBoom)
		}
		if devices != nil {
			t.Errorf("Discover devices = %v, want nil", devices)
		}
		if d.findServersCalls != 1 {
			t.Errorf("disc.FindServers calls = %d, want 1", d.findServersCalls)
		}
	})
}

func TestListInterfaces(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces func(*testing.T) []domain.InterfaceAddress
		readErr    error
		want       func(*testing.T) []domain.InterfaceAddress
	}{
		{
			name: "filters non-ipv4 and injects loopback",
			interfaces: func(t *testing.T) []domain.InterfaceAddress {
				return []domain.InterfaceAddress{
					interfaceAddress(t, "eth0", "10.0.0.2/24"),
					interfaceAddress(t, "eth0", "10.0.0.1/24"),
					interfaceAddress(t, "wg0", "192.168.2.5/24"),
					interfaceAddress(t, "eth1", "fd00::1/64"),
					{Name: "nilnet", Network: nil},
				}
			},
			want: func(t *testing.T) []domain.InterfaceAddress {
				return []domain.InterfaceAddress{
					interfaceAddress(t, "eth0", "10.0.0.1/24"),
					interfaceAddress(t, "eth0", "10.0.0.2/24"),
					interfaceAddress(t, "wg0", "192.168.2.5/24"),
					interfaceAddress(t, "Loopback", "127.0.0.1/8"),
				}
			},
		},
		{
			name: "keeps existing loopback",
			interfaces: func(t *testing.T) []domain.InterfaceAddress {
				return []domain.InterfaceAddress{
					interfaceAddress(t, "lo", "127.0.0.1/8"),
					interfaceAddress(t, "eth0", "10.0.0.1/24"),
				}
			},
			want: func(t *testing.T) []domain.InterfaceAddress {
				return []domain.InterfaceAddress{
					interfaceAddress(t, "eth0", "10.0.0.1/24"),
					interfaceAddress(t, "lo", "127.0.0.1/8"),
				}
			},
		},
		{
			name:    "propagates read error",
			readErr: errors.New("read interfaces failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u, _, d, _ := newTestUsecase()
			d.readInterfacesErr = tt.readErr
			if tt.interfaces != nil {
				d.interfaces = tt.interfaces(t)
			}

			got, err := u.ListInterfaces()
			if tt.readErr != nil {
				if !errors.Is(err, tt.readErr) {
					t.Fatalf("ListInterfaces error = %v, want %v", err, tt.readErr)
				}
				if got != nil {
					t.Errorf("ListInterfaces result = %v, want nil", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ListInterfaces: %v", err)
			}
			want := tt.want(t)
			if len(got) != len(want) {
				t.Fatalf("ListInterfaces returned %d items, want %d: %+v", len(got), len(want), got)
			}
			for i := range want {
				if got[i].Name != want[i].Name || got[i].IP() != want[i].IP() || got[i].NetworkString() != want[i].NetworkString() {
					t.Errorf("result[%d] = {Name:%q IP:%q Network:%q}, want {Name:%q IP:%q Network:%q}",
						i,
						got[i].Name, got[i].IP(), got[i].NetworkString(),
						want[i].Name, want[i].IP(), want[i].NetworkString(),
					)
				}
			}
			if d.readInterfacesCalls != 1 {
				t.Errorf("disc.ReadInterfaces calls = %d, want 1", d.readInterfacesCalls)
			}
		})
	}
}

func TestStart(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		u, m, d, _ := newTestUsecase()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		if err := u.Start(ctx); err != nil {
			t.Fatalf("Start: %v", err)
		}
		if m.startServerCalls != 1 {
			t.Errorf("con.StartServer calls = %d, want 1", m.startServerCalls)
		}
		if m.startServerCtx != ctx {
			t.Error("con.StartServer received a different context")
		}
		if d.findClientCalls != 1 {
			t.Errorf("disc.FindClient calls = %d, want 1", d.findClientCalls)
		}
		if d.findClientCtx != ctx {
			t.Error("disc.FindClient received a different context")
		}
	})

	t.Run("propagates start server error", func(t *testing.T) {
		t.Parallel()
		u, m, d, _ := newTestUsecase()
		errBoom := errors.New("server failed to start")
		m.startServerErr = errBoom

		if err := u.Start(t.Context()); !errors.Is(err, errBoom) {
			t.Fatalf("Start error = %v, want %v", err, errBoom)
		}
		if d.findClientCalls != 0 {
			t.Errorf("disc.FindClient calls = %d, want 0", d.findClientCalls)
		}
	})

	t.Run("propagates find client error", func(t *testing.T) {
		t.Parallel()
		u, _, d, _ := newTestUsecase()
		errBoom := errors.New("discovery failed to start")
		d.findClientErr = errBoom

		if err := u.Start(t.Context()); !errors.Is(err, errBoom) {
			t.Fatalf("Start error = %v, want %v", err, errBoom)
		}
		if d.findClientCalls != 1 {
			t.Errorf("disc.FindClient calls = %d, want 1", d.findClientCalls)
		}
	})

	t.Run("canceled context", func(t *testing.T) {
		t.Parallel()
		u, m, d, _ := newTestUsecase()
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		if err := u.Start(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("Start error = %v, want %v", err, context.Canceled)
		}
		if m.startServerCalls != 0 {
			t.Errorf("con.StartServer calls = %d, want 0", m.startServerCalls)
		}
		if d.findClientCalls != 0 {
			t.Errorf("disc.FindClient calls = %d, want 0", d.findClientCalls)
		}
	})

	t.Run("canceled after server start", func(t *testing.T) {
		t.Parallel()
		u, m, d, _ := newTestUsecase()
		started := make(chan struct{})
		d.findClientStarted = started
		d.findClientHang = true

		ctx, cancel := context.WithCancel(t.Context())
		errCh := make(chan error, 1)
		go func() { errCh <- u.Start(ctx) }()

		select {
		case <-started:
		case <-t.Context().Done():
			t.Fatal("FindClient was not called")
		}
		cancel()

		select {
		case err := <-errCh:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("Start error = %v, want %v", err, context.Canceled)
			}
		case <-t.Context().Done():
			t.Fatal("Start did not return after cancel")
		}
		if m.startServerCalls != 1 {
			t.Errorf("con.StartServer calls = %d, want 1", m.startServerCalls)
		}
		if d.findClientCalls != 1 {
			t.Errorf("disc.FindClient calls = %d, want 1", d.findClientCalls)
		}
	})
}

func TestStop(t *testing.T) {
	t.Parallel()

	t.Run("delegates to messaging", func(t *testing.T) {
		t.Parallel()
		u, m, _, _ := newTestUsecase()

		if err := u.Stop(t.Context()); err != nil {
			t.Fatalf("Stop: %v", err)
		}
		if m.stopCalls != 1 {
			t.Fatalf("con.Stop calls = %d, want 1", m.stopCalls)
		}
		if m.stopCtx != t.Context() {
			t.Error("con.Stop received a different context")
		}
	})

	t.Run("propagates stop error", func(t *testing.T) {
		t.Parallel()
		u, m, _, _ := newTestUsecase()
		errBoom := errors.New("stop failed")
		m.stopErr = errBoom

		if err := u.Stop(t.Context()); !errors.Is(err, errBoom) {
			t.Fatalf("Stop error = %v, want %v", err, errBoom)
		}
		if m.stopCalls != 1 {
			t.Errorf("con.Stop calls = %d, want 1", m.stopCalls)
		}
	})
}

func TestEvents(t *testing.T) {
	t.Parallel()
	u, _, _, _ := newTestUsecase()

	ch := u.Events()
	if ch == nil {
		t.Fatal("Events() returned nil channel")
	}
	if got := u.Events(); got != ch {
		t.Error("Events() returned a different channel between calls")
	}
}

func startPumpTest(t *testing.T) (*Usecase, *fakeMessager, *fakeRepository, context.CancelFunc) {
	t.Helper()
	u, m, _, repo := newTestUsecase()
	ctx, cancel := context.WithCancel(t.Context())
	if err := u.Start(ctx); err != nil {
		cancel()
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(cancel)
	return u, m, repo, cancel
}

func TestPumpEvents(t *testing.T) {
	t.Parallel()

	device := domain.NewDevice(uuid.MustParse("22222222-2222-2222-2222-222222222222"), "192.168.1.10:8080")

	t.Run("stores incoming message and forwards event", func(t *testing.T) {
		t.Parallel()
		u, m, repo, _ := startPumpTest(t)

		incoming := domain.NewMessage(device, "hello", false)
		m.events <- domain.NewEventMessageReceived(incoming)

		event := nextEvent(t, u, domain.EventMessageReceived)
		if event.Text() != "hello" {
			t.Errorf("event text = %q, want %q", event.Text(), "hello")
		}
		if event.Err() != nil {
			t.Errorf("event err = %v, want nil", event.Err())
		}
		if len(repo.createdDevices) != 1 {
			t.Fatalf("repo.CreateNewDevice calls = %d, want 1", len(repo.createdDevices))
		}
		if len(repo.messages) != 1 {
			t.Fatalf("repo.CreateMessage calls = %d, want 1", len(repo.messages))
		}
		msg := repo.messages[0]
		if msg.Id() != incoming.Id() {
			t.Fatal("incoming message ID changed")
		}
		if msg.Outgoing() {
			t.Error("stored incoming message outgoing = true, want false")
		}
		if msg.Text() != "hello" {
			t.Errorf("stored message text = %q, want %q", msg.Text(), "hello")
		}
		msgDevice := msg.Device()
		if msgDevice.Id() != device.Id() {
			t.Errorf("stored message device id = %v, want %v", msgDevice.Id(), device.Id())
		}
	})

	t.Run("registers incoming device once", func(t *testing.T) {
		t.Parallel()
		u, m, repo, _ := startPumpTest(t)

		m.events <- domain.NewEventMessageReceived(domain.NewMessage(device, "one", false))
		m.events <- domain.NewEventMessageReceived(domain.NewMessage(device, "two", false))

		first := nextEvent(t, u, domain.EventMessageReceived)
		second := nextEvent(t, u, domain.EventMessageReceived)
		if first.Text() != "one" {
			t.Errorf("first event text = %q, want %q", first.Text(), "one")
		}
		if second.Text() != "two" {
			t.Errorf("second event text = %q, want %q", second.Text(), "two")
		}
		if len(repo.createdDevices) != 1 {
			t.Errorf("repo.CreateNewDevice calls = %d, want 1", len(repo.createdDevices))
		}
		if len(repo.messages) != 2 {
			t.Fatalf("repo.CreateMessage calls = %d, want 2", len(repo.messages))
		}
		for i, msg := range repo.messages {
			if msg.Outgoing() {
				t.Errorf("messages[%d] outgoing = true, want false", i)
			}
		}
	})

	t.Run("forwards incoming message with repository error", func(t *testing.T) {
		t.Parallel()
		u, m, repo, _ := startPumpTest(t)
		errDB := errors.New("db down")
		repo.createMessageErr = errDB
		m.events <- domain.NewEventMessageReceived(domain.NewMessage(device, "x", false))

		event := nextEvent(t, u, domain.EventMessageReceived)
		if event.Text() != "x" {
			t.Errorf("event text = %q, want %q", event.Text(), "x")
		}
		if !errors.Is(event.Err(), errDB) {
			t.Errorf("event err = %v, want %v", event.Err(), errDB)
		}
		if len(repo.createdDevices) != 1 {
			t.Errorf("repo.CreateNewDevice calls = %d, want 1", len(repo.createdDevices))
		}
		if len(repo.messages) != 0 {
			t.Errorf("repo.CreateMessage calls = %d, want 0", len(repo.messages))
		}
	})

	t.Run("forwards non-message events unchanged", func(t *testing.T) {
		t.Parallel()
		u, m, repo, _ := startPumpTest(t)

		m.events <- domain.NewEventEventConnectReady(device)
		readyEvent := nextEvent(t, u, domain.EventConnectReady)
		readyDevice := readyEvent.Device()
		if readyDevice.Id() != device.Id() || readyDevice.Address() != device.Address() {
			t.Errorf("ready event device = (%v, %q), want (%v, %q)", readyDevice.Id(), readyDevice.Address(), device.Id(), device.Address())
		}

		m.events <- domain.NewEventConnectionClosed(device, nil)
		closedEvent := nextEvent(t, u, domain.EventConnectionClosed)
		closedDevice := closedEvent.Device()
		if closedDevice.Id() != device.Id() || closedDevice.Address() != device.Address() {
			t.Errorf("closed event device = (%v, %q), want (%v, %q)", closedDevice.Id(), closedDevice.Address(), device.Id(), device.Address())
		}

		if len(repo.createdDevices) != 0 {
			t.Errorf("repo.CreateNewDevice calls = %d, want 0", len(repo.createdDevices))
		}
		if len(repo.messages) != 0 {
			t.Errorf("repo.CreateMessage calls = %d, want 0", len(repo.messages))
		}
	})

	t.Run("stops on cancel", func(t *testing.T) {
		t.Parallel()
		u, m, _, cancel := startPumpTest(t)

		cancel()
		// Даём pumpEvents увидеть отмену и выйти до отправки позднего события.
		time.Sleep(20 * time.Millisecond)
		m.events <- domain.NewEventMessageReceived(domain.NewMessage(device, "late", false))

		select {
		case event := <-u.Events():
			t.Fatalf("pump forwarded event after cancel: %s", event.Type())
		case <-time.After(50 * time.Millisecond):
		}
	})
}

func nextEvent(t *testing.T, u *Usecase, kind domain.EventType) domain.Event {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	for {
		select {
		case event, ok := <-u.Events():
			if !ok {
				t.Fatalf("events channel closed while waiting for %s", kind)
			}
			if event.Type() == kind {
				return event
			}
		case <-ctx.Done():
			t.Fatalf("waiting for %s: %v", kind, ctx.Err())
		}
	}
}

func TestListServers(t *testing.T) {
	t.Parallel()

	idA := uuid.MustParse("00000000-0000-0000-0000-00000000000a")
	idB := uuid.MustParse("00000000-0000-0000-0000-00000000000b")
	idC := uuid.MustParse("00000000-0000-0000-0000-00000000000c")
	idD := uuid.MustParse("00000000-0000-0000-0000-00000000000d")

	tests := []struct {
		name    string
		servers map[uuid.UUID]string
		want    []struct {
			id      uuid.UUID
			address string
		}
	}{
		{
			name:    "empty",
			servers: nil,
			want:    nil,
		},
		{
			name: "filters invalid and sorts by address",
			servers: map[uuid.UUID]string{
				idA:        "192.168.1.2:9000",
				idB:        "10.0.0.1:8000",
				idC:        "LOCALHOST:9000",
				idD:        " 192.168.1.9:0 ",
				uuid.New(): "0.0.0.0:7000",
				uuid.New(): "224.0.0.1:9000",
				uuid.New(): ":9000",
				uuid.New(): "bad",
			},
			want: []struct {
				id      uuid.UUID
				address string
			}{
				{id: idB, address: "10.0.0.1:8000"},
				{id: idA, address: "192.168.1.2:9000"},
				{id: idC, address: "localhost:9000"},
			},
		},
		{
			name: "ipv6 servers",
			servers: map[uuid.UUID]string{
				idA: "[::1]:9000",
				idB: "[::]:9000",
			},
			want: []struct {
				id      uuid.UUID
				address string
			}{
				{id: idA, address: "[::1]:9000"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := listServers(tt.servers)
			if len(got) != len(tt.want) {
				t.Fatalf("listServers returned %d devices, want %d: %+v", len(got), len(tt.want), got)
			}
			for i, w := range tt.want {
				if got[i].Id() != w.id {
					t.Errorf("devices[%d].Id() = %v, want %v", i, got[i].Id(), w.id)
				}
				if got[i].Address() != w.address {
					t.Errorf("devices[%d].Address() = %q, want %q", i, got[i].Address(), w.address)
				}
			}
		})
	}
}

func interfaceAddress(t *testing.T, name, cidr string) domain.InterfaceAddress {
	t.Helper()
	ip, network, err := net.ParseCIDR(cidr)
	if err != nil {
		t.Fatalf("net.ParseCIDR(%q): %v", cidr, err)
	}
	return domain.InterfaceAddress{
		Name:    name,
		Network: &net.IPNet{IP: ip, Mask: network.Mask},
	}
}
